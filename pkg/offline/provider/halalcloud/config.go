package halalcloud

import (
	"os"
	"strconv"
	"time"
)

func ConfigFromEnv() ClientConfig {
	timeout := 15 * time.Second
	if t := os.Getenv("HALALCLOUD_TIMEOUT"); t != "" {
		if v, err := strconv.Atoi(t); err == nil && v > 0 {
			timeout = time.Duration(v) * time.Second
		}
	}
	return ClientConfig{
		APIKey:     os.Getenv("HALALCLOUD_API_KEY"),
		APISecret:  os.Getenv("HALALCLOUD_API_SECRET"),
		Endpoint:   os.Getenv("HALALCLOUD_ENDPOINT"), // default is openapi.2dland.cn if empty
		Timeout:    timeout,
		ConfigFile: os.Getenv("HALALCLOUD_CONFIG_FILE"),
	}
}