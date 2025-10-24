package registry

import (
	"errors"
	"sync"

	"github.com/githubstu01/NAS-TOOL/pkg/offline/provider/halalcloud"
)

type ProviderFactory func() (interface{}, error)

var (
	mu        sync.Mutex
	factories = map[string]ProviderFactory{}
)

func Register(name string, f ProviderFactory) {
	mu.Lock()
	defer mu.Unlock()
	factories[name] = f
}

func NewProvider(name string) (interface{}, error) {
	mu.Lock()
	defer mu.Unlock()
	if f, ok := factories[name]; ok {
		return f()
	}
	return nil, errors.New("provider not found")
}

func init() {
	Register("halalcloud", func() (interface{}, error) {
		cfg := halalcloud.ConfigFromEnv()
		return halalcloud.New(cfg)
	})
}