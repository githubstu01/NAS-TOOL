package registry

import (
	"context"
	"errors"
	"sync"

	"github.com/githubstu01/NAS-TOOL/pkg/offline/provider/halalcloud"
)

// Provider is the interface that all offline download providers must implement.
type Provider interface {
	CreateTask(ctx context.Context, sourceURL, filename string) (string, error)
	GetTask(ctx context.Context, providerTaskID string) (*TaskInfo, error)
}

// TaskInfo represents normalized task information from any provider.
type TaskInfo struct {
	ProviderTaskID string
	Status         string
	FileName       string
	RemoteURL      string
	Error          string
}

// ProviderFactory is a function that creates a new provider instance.
type ProviderFactory func() (Provider, error)

var (
	mu        sync.RWMutex
	providers = make(map[string]ProviderFactory)
)

// Register registers a provider factory with the given name.
func Register(name string, factory ProviderFactory) {
	mu.Lock()
	defer mu.Unlock()
	providers[name] = factory
}

// Get returns a provider instance for the given name.
func Get(name string) (Provider, error) {
	mu.RLock()
	factory, ok := providers[name]
	mu.RUnlock()

	if !ok {
		return nil, errors.New("provider not found: " + name)
	}

	return factory()
}

// List returns all registered provider names.
func List() []string {
	mu.RLock()
	defer mu.RUnlock()

	names := make([]string, 0, len(providers))
	for name := range providers {
		names = append(names, name)
	}
	return names
}

func init() {
	// Register the halalcloud provider
	Register("halalcloud", func() (Provider, error) {
		cfg := halalcloud.ConfigFromEnv()
		provider, err := halalcloud.New(cfg)
		if err != nil {
			return nil, err
		}
		// Return adapter to convert halalcloud.HalalCloudProvider to registry.Provider
		return &halalcloudAdapter{provider: provider}, nil
	})
}

// halalcloudAdapter adapts the halalcloud provider to the registry.Provider interface.
type halalcloudAdapter struct {
	provider *halalcloud.HalalCloudProvider
}

func (a *halalcloudAdapter) CreateTask(ctx context.Context, sourceURL, filename string) (string, error) {
	return a.provider.CreateTask(ctx, sourceURL, filename)
}

func (a *halalcloudAdapter) GetTask(ctx context.Context, providerTaskID string) (*TaskInfo, error) {
	info, err := a.provider.GetTask(ctx, providerTaskID)
	if err != nil {
		return nil, err
	}

	// Convert halalcloud.TaskInfo to registry.TaskInfo
	return &TaskInfo{
		ProviderTaskID: info.ProviderTaskID,
		Status:         string(info.Status),
		FileName:       info.FileName,
		RemoteURL:      info.RemoteURL,
		Error:          info.Error,
	}, nil
}
