package kvgo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
)

var (
	ErrNotFound    = errors.New("kvgo: key not found")
	ErrUnavailable = errors.New("kvgo: cluster unavailable")
)

type Store interface {
	Get(context.Context, string) (string, error)
	Put(context.Context, string, string) error
}

type Client struct {
	endpoints []string
	http      *http.Client
	token     string
	next      atomic.Uint64
}

func NewClient(endpoints []string, httpClient *http.Client, token string) *Client {
	copied := append([]string(nil), endpoints...)
	return &Client{endpoints: copied, http: httpClient, token: token}
}

func (c *Client) Get(ctx context.Context, key string) (string, error) {
	if len(c.endpoints) == 0 {
		return "", ErrUnavailable
	}
	start := int(c.next.Add(1)-1) % len(c.endpoints)
	foundMissing := false
	var lastErr error
	for offset := range len(c.endpoints) {
		endpoint := c.endpoints[(start+offset)%len(c.endpoints)]
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"/keys/"+url.PathEscape(key), nil)
		if err != nil {
			return "", err
		}
		c.authorize(request)
		response, err := c.http.Do(request)
		if err != nil {
			lastErr = err
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(response.Body, 1<<20))
		response.Body.Close()
		if readErr != nil {
			lastErr = readErr
			continue
		}
		switch response.StatusCode {
		case http.StatusOK:
			var payload struct {
				Message string `json:"message"`
			}
			if err := json.Unmarshal(body, &payload); err != nil {
				return "", fmt.Errorf("decode kvgo response: %w", err)
			}
			return payload.Message, nil
		case http.StatusNotFound:
			foundMissing = true
		default:
			lastErr = fmt.Errorf("kvgo GET from %s returned %s: %s", endpoint, response.Status, strings.TrimSpace(string(body)))
		}
	}
	if foundMissing && lastErr == nil {
		return "", ErrNotFound
	}
	if foundMissing {
		return "", ErrNotFound
	}
	if lastErr != nil {
		return "", fmt.Errorf("%w: %v", ErrUnavailable, lastErr)
	}
	return "", ErrUnavailable
}

func (c *Client) Put(ctx context.Context, key, value string) error {
	if len(c.endpoints) == 0 {
		return ErrUnavailable
	}
	encoded, err := json.Marshal(map[string]string{key: value})
	if err != nil {
		return err
	}
	start := int(c.next.Add(1)-1) % len(c.endpoints)
	var lastErr error
	for offset := range len(c.endpoints) {
		endpoint := c.endpoints[(start+offset)%len(c.endpoints)]
		request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+"/keys", bytes.NewReader(encoded))
		if err != nil {
			return err
		}
		request.Header.Set("Content-Type", "application/json")
		c.authorize(request)
		response, err := c.http.Do(request)
		if err != nil {
			lastErr = err
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(response.Body, 1<<20))
		response.Body.Close()
		if readErr != nil {
			lastErr = readErr
			continue
		}
		if response.StatusCode == http.StatusOK {
			return nil
		}
		if response.StatusCode == http.StatusConflict || response.StatusCode == http.StatusServiceUnavailable {
			lastErr = fmt.Errorf("%s returned %s", endpoint, response.Status)
			continue
		}
		lastErr = fmt.Errorf("kvgo PUT to %s returned %s: %s", endpoint, response.Status, strings.TrimSpace(string(body)))
	}
	if lastErr != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, lastErr)
	}
	return ErrUnavailable
}

func (c *Client) authorize(request *http.Request) {
	if c.token != "" {
		request.Header.Set("Authorization", "Bearer "+c.token)
	}
}
