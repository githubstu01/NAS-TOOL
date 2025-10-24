package halalcloud

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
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

	// Parse the URL first to get task metadata
	parseReq := &offline.TaskParseRequest{
		Url: sourceURL,
	}

	parseResp, err := svc.Parse(ctx, parseReq)
	if err != nil {
		return "", fmt.Errorf("halalcloud parse task error: %w", err)
	}

	// Create the task using the parsed metadata
	// The Add method requires a UserTask structure
	addReq := &offline.UserTask{
		Url:  sourceURL,
		Name: filename,
		File: filename,
	}

	// If parse returned task metadata, use the task identity
	if parseResp.Meta != nil && parseResp.Meta.Identity != "" {
		addReq.TaskIdentity = parseResp.Meta.Identity
	}

	resp, err := svc.Add(ctx, addReq)
	if err != nil {
		return "", fmt.Errorf("halalcloud create task error: %w", err)
	}

	// The Identity field is the task ID
	if resp != nil && resp.Identity != "" {
		return resp.Identity, nil
	}

	// Fallback: try to extract ID from JSON response
	raw, _ := json.Marshal(resp)
	var m map[string]interface{}
	_ = json.Unmarshal(raw, &m)

	// search for common id keys
	var findString func(map[string]interface{}, []string) (string, bool)
	findString = func(m map[string]interface{}, keys []string) (string, bool) {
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

	candidates := []string{"identity", "task_identity", "taskIdentity", "id"}
	if id, ok := findString(m, candidates); ok {
		return id, nil
	}

	return "", errors.New("provider response does not contain task id (please inspect RawResponse)")
}

// GetTask queries the provider for task status and attempts to map it to TaskInfo.
func (p *HalalCloudProvider) GetTask(ctx context.Context, providerTaskID string) (*TaskInfo, error) {
	svc := offline.NewOfflineTaskService(p.client)

	// List all tasks and find the one matching the providerTaskID
	listReq := &offline.OfflineTaskListRequest{}

	listResp, err := svc.List(ctx, listReq)
	if err != nil {
		return nil, fmt.Errorf("halalcloud list tasks error: %w", err)
	}

	// Find the task by identity
	var task *offline.UserTask
	if listResp.Tasks != nil {
		for _, t := range listResp.Tasks {
			if t.Identity == providerTaskID {
				task = t
				break
			}
		}
	}

	if task == nil {
		return nil, fmt.Errorf("task not found: %s", providerTaskID)
	}

	// Convert UserTask to TaskInfo
	i := &TaskInfo{
		ProviderTaskID: task.Identity,
		Status:         StatusUnknown,
	}

	// Map status from int32 to TaskStatus
	// Based on SDK: 0=pending, 1=running, 2=success, 3=failed (common pattern)
	switch task.Status {
	case 0:
		i.Status = StatusPending
	case 1:
		i.Status = StatusRunning
	case 2:
		i.Status = StatusSuccess
	case 3:
		i.Status = StatusFailed
	default:
		i.Status = StatusUnknown
	}

	i.FileName = task.Name
	i.RemoteURL = task.Url
	i.Error = task.Message

	// Parse timestamps
	if task.CreateTs > 0 {
		t := time.Unix(task.CreateTs, 0)
		i.StartedAt = &t
	}
	if task.UpdateTs > 0 && task.Status == 2 {
		t := time.Unix(task.UpdateTs, 0)
		i.FinishedAt = &t
	}

	raw, _ := json.Marshal(task)
	i.RawResponse = raw

	return i, nil
}

// GetTaskLegacy is a fallback method that uses generic JSON parsing
// for compatibility with different SDK versions or response formats.
func (p *HalalCloudProvider) GetTaskLegacy(ctx context.Context, providerTaskID string) (*TaskInfo, error) {
	svc := offline.NewOfflineTaskService(p.client)

	// List tasks and convert to generic map for parsing
	listReq := &offline.OfflineTaskListRequest{}

	listResp, err := svc.List(ctx, listReq)
	if err != nil {
		return nil, fmt.Errorf("halalcloud list tasks error: %w", err)
	}

	raw, _ := json.Marshal(listResp)
	var m map[string]interface{}
	_ = json.Unmarshal(raw, &m)

	i := &TaskInfo{
		ProviderTaskID: providerTaskID,
		RawResponse:    raw,
		Status:         StatusUnknown,
	}

	// TODO: Implement generic JSON parsing to find task by ID
	// This is a fallback for different response formats

	return i, nil
}