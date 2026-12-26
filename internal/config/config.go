package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	Address        string
	KVGOEndpoints  []string
	KVGOAuthToken  string
	AdminToken     string
	RequestTimeout time.Duration
}

func Load() (Config, error) {
	endpointsValue := strings.TrimSpace(os.Getenv("KVGO_ENDPOINTS"))
	if endpointsValue == "" {
		endpointsValue = "http://127.0.0.1:8080,http://127.0.0.1:8081,http://127.0.0.1:8082"
	}
	endpoints := make([]string, 0)
	for _, endpoint := range strings.Split(endpointsValue, ",") {
		endpoint = strings.TrimRight(strings.TrimSpace(endpoint), "/")
		if endpoint != "" {
			endpoints = append(endpoints, endpoint)
		}
	}
	if len(endpoints) == 0 {
		return Config{}, fmt.Errorf("KVGO_ENDPOINTS must contain at least one endpoint")
	}

	address := strings.TrimSpace(os.Getenv("FLAGGO_ADDR"))
	if address == "" {
		address = "127.0.0.1:8090"
	}
	return Config{
		Address:        address,
		KVGOEndpoints:  endpoints,
		KVGOAuthToken:  os.Getenv("KVGO_API_TOKEN"),
		AdminToken:     os.Getenv("FLAGGO_ADMIN_TOKEN"),
		RequestTimeout: 5 * time.Second,
	}, nil
}
