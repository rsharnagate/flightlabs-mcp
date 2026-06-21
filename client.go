package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

type Client struct {
	baseURL    string
	accessKey  string
	httpClient *http.Client
}

func NewClient() (*Client, error) {
	key := os.Getenv("FLIGHTLABS_ACCESS_KEY")
	if key == "" {
		return nil, fmt.Errorf("FLIGHTLABS_ACCESS_KEY env var required")
	}
	base := os.Getenv("FLIGHTLABS_BASE_URL")
	if base == "" {
		base = "https://www.goflightlabs.com"
	}
	return &Client{
		baseURL:    base,
		accessKey:  key,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}, nil
}

func (c *Client) Get(path string, params map[string]string) (map[string]interface{}, error) {
	u, err := url.Parse(c.baseURL + path)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("access_key", c.accessKey)
	for k, v := range params {
		if v != "" {
			q.Set(k, v)
		}
	}
	u.RawQuery = q.Encode()

	resp, err := c.httpClient.Get(u.String())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("decode error: %w, body: %s", err, string(body))
	}
	return result, nil
}
