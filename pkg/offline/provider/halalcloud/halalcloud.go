package halalcloud

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	apiclient "github.com/halalcloud/golang-sdk-lite/halalcloud/apiclient"
	hcconfig "github.com/halalcloud/golang-sdk-lite/halalcloud/config"
	offline "github.com/halalcloud/golang-sdk-lite/halalcloud/services/offline"
)

// ClientConfig holds the minimal config we need to instantiate the halalcloud client.
type ClientConfig struct {
	APIKey     string
	APISecret  string
	Endpoint   string // e.g. "openapi.2dland.cn"
	Timeout    time.Duration
	ConfigFile string // optional: path to token/config store file for the SDK
}

type HalalCloudProvider struct {
	cfg    ClientConfig
	client *apiclient.Client
}

// New creates a provider instance and initializes the halalcloud SDK client.
func New(cfg ClientConfig) (*HalalCloudProvider, error) {
	if cfg.APIKey == "" || cfg.APISecret == "" {
		return nil, errors.New("missing halalcloud api credentials")
	}
	if cfg.Endpoint == "" {
		cfg.Endpoint = "openapi.2dland.cn"
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 15 * time.Second
	}

	// Ensure a config file for SDK token storage exists (SDK example used NewLocalFileConfigStore)
	configFile := cfg.ConfigFile
	if configFile == "" {
		configFile = filepath.Join(os.TempDir(), "halalcloud_config.json")
	}

	cfgStore := hcconfig.NewLocalFileConfigStore(configFile)

	// Construct client using the example signature:
	client := apiclient.NewClient(
		nil, // http client nil -> SDK will create default
		cfg.Endpoint,
		cfg.APIKey,
		cfg.APISecret,
		cfgStore,
		apiclient.WithTimeout(cfg.Timeout),
	)

	return &HalalCloudProvider{
		cfg:    cfg,
		client: client,
	}, nil
}

// TaskStatus is a normalized status for nastool
type TaskStatus string

const (
	StatusPending TaskStatus = "pending"
	StatusRunning TaskStatus = "running"
	StatusSuccess TaskStatus = "finished"
	StatusFailed  TaskStatus = "failed"
	StatusUnknown TaskStatus = "unknown"
)

type TaskInfo struct {
	ProviderTaskID string
	Status         TaskStatus
	FileName       string
	RemoteURL      string
	StartedAt      *time.Time
	FinishedAt     *time.Time
	Error          string
	RawResponse    json.RawMessage // keep raw response for debugging
}

// CreateTask creates an offline download task on halalcloud and returns the provider task id.
func (p *HalalCloudProvider) CreateTask(ctx context.Context, sourceURL, filename string) (string, error) {
	svc := offline.NewOfflineTaskService(p.client)

	// TODO: 如果 SDK 的请求结构和字段名不同，请根据 SDK 调整 OfflineTaskCreateRequest 字段
	createReq := &offline.OfflineTaskCreateRequest{
		Url:      sourceURL,
		Filename: filename,
		// 可选字段如 Callback 等请按 SDK 添加
	}

	resp, err := svc.Create(ctx, createReq)
	if err != nil {
		return "", fmt.Errorf("halalcloud create task error: %w", err)
	}

	raw, _ := json.Marshal(resp)
	var m map[string]interface{}
	_ = json.Unmarshal(raw, &m)

	// search for common id keys
	findString := func(m map[string]interface{}, keys []string) (string, bool) {
		for _, k := range keys {
			if v, ok := m[k]; ok {
				switch t := v.(type) {
				case string:
					if t != "" {
						return t, true
					}
				case float64:
					return fmt.Sprintf("%.0f", t), true
				}
			}
		}
		for _, candidate := range []string{"data", "result", "payload"} {
			if sub, ok := m[candidate]; ok {
				if sm, ok := sub.(map[string]interface{}); ok {
					if s, ok := findString(sm, keys); ok {
						return s, true
					}
				}
			}
		}
		return "", false
	}

	candidates := []string{"task_id", "taskId", "id", "job_id", "jobId", "taskID"}
	if id, ok := findString(m, candidates); ok {
		return id, nil
	}

	// fallback: return entire raw response string
	if s, _ := json.Marshal(m); len(s) > 0 {
		return string(s), nil
	}

	return "", errors.New("provider response does not contain task id (please inspect RawResponse)")
}

// GetTask queries the provider for task status and attempts to map it to TaskInfo.
func (p *HalalCloudProvider) GetTask(ctx context.Context, providerTaskID string) (*TaskInfo, error) {
	svc := offline.NewOfflineTaskService(p.client)

	// TODO: 根据 SDK 调整请求结构体字段名
	getReq := &offline.OfflineTaskGetRequest{
		TaskId: providerTaskID,
	}

	resp, err := svc.Get(ctx, getReq)
	if err != nil {
		return nil, fmt.Errorf("halalcloud get task error: %w", err)
	}

	raw, _ := json.Marshal(resp)
	var m map[string]interface{}
	_ = json.Unmarshal(raw, &m)

	i := &TaskInfo{
		ProviderTaskID: providerTaskID,
		RawResponse:    raw,
		Status:         StatusUnknown,
	}

	lookupString := func(keys ...string) (string, bool) {
		for _, k := range keys {
			if v, ok := m[k]; ok {
				if s, ok := v.(string); ok && s != "" {
					return s, true
				}
			}
		}
		for _, candidate := range []string{"data", "result", "payload"} {
			if sub, ok := m[candidate]; ok {
				if sm, ok := sub.(map[string]interface{}); ok {
					for _, k := range keys {
						if v, ok := sm[k]; ok {
							if s, ok := v.(string); ok && s != "" {
								return s, true
							}
						}
					}
				}
			}
		}
		return "", false
	}

	// Parse status
	if s, ok := lookupString("status", "state", "task_status", "code"); ok {
		ls := strings.ToLower(s)
		switch {
		case strings.Contains(ls, "success") || strings.Contains(ls, "finished") || strings.Contains(ls, "done"):
			i.Status = StatusSuccess
		case strings.Contains(ls, "fail") || strings.Contains(ls, "failed") || strings.Contains(ls, "error"):
			i.Status = StatusFailed
		case strings.Contains(ls, "running") || strings.Contains(ls, "processing") || strings.Contains(ls, "doing"):
			i.Status = StatusRunning
		case strings.Contains(ls, "pending") || strings.Contains(ls, "queued") || strings.Contains(ls, "created"):
			i.Status = StatusPending
		default:
			i.Status = StatusUnknown
		}
	}

	if url, ok := lookupString("file_url", "download_url", "url", "fileUrl", "downloadUrl"); ok {
		i.RemoteURL = url
	}
	if fn, ok := lookupString("filename", "file_name", "name"); ok {
		i.FileName = fn
	}
	if emsg, ok := lookupString("error", "message", "msg", "err"); ok {
		i.Error = emsg
	}

	parseTimeCandidate := func(keys ...string) *time.Time {
		for _, k := range keys {
			if v, ok := m[k]; ok {
				if s, ok := v.(string); ok && s != "" {
					if t, err := time.Parse(time.RFC3339, s); err == nil {
						return &t
					}
				}
			}
		}
		for _, candidate := range []string{"data", "result", "payload"} {
			if sub, ok := m[candidate]; ok {
				if sm, ok := sub.(map[string]interface{}); ok {
					for _, k := range keys {
						if v, ok := sm[k]; ok {
							if s, ok := v.(string); ok && s != "" {
								if t, err := time.Parse(time.RFC3339, s); err == nil {
									return &t
								}
							}
						}
					}
				}
			}
		}
		return nil
	}
	i.StartedAt = parseTimeCandidate("started_at", "start_time", "created_at", "create_time")
	i.FinishedAt = parseTimeCandidate("finished_at", "end_time", "complete_time")

	return i, nil
}