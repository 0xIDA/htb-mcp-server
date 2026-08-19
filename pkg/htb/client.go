package htb

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/0xIDA/htb-mcp-server/pkg/config"
)

// Client represents an HTB API client
type Client struct {
	httpClient *http.Client
	config     *config.Config
	baseURL    string
}

// NewClient creates a new HTB API client
func NewClient(cfg *config.Config) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: cfg.RequestTimeout,
		},
		config:  cfg,
		baseURL: cfg.HTBBaseURL,
	}
}

// Request makes an authenticated HTTP request to the HTB API (v4 base URL).
func (c *Client) Request(ctx context.Context, method, endpoint string, body interface{}) (*http.Response, error) {
	return c.requestURL(ctx, method, c.config.GetHTBAPIURL(endpoint), body)
}

// RequestV5 makes an authenticated HTTP request against the HTB API v5 base URL.
func (c *Client) RequestV5(ctx context.Context, method, endpoint string, body interface{}) (*http.Response, error) {
	return c.requestURL(ctx, method, c.config.GetHTBAPIURLV5(endpoint), body)
}

// RequestExperience makes an authenticated HTTP request against the HTB Experience API.
func (c *Client) RequestExperience(ctx context.Context, method, endpoint string, body interface{}) (*http.Response, error) {
	return c.requestURL(ctx, method, c.config.GetHTBExperienceAPIURL(endpoint), body)
}

func (c *Client) requestURL(ctx context.Context, method, url string, body interface{}) (*http.Response, error) {
	var reqBody io.Reader

	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Match browser app headers where possible (own endpoint is picky about Accept).
	req.Header.Set("User-Agent", "htb-mcp-server/1.0")
	req.Header.Set("Authorization", "Bearer "+c.config.HTBToken)
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Origin", "https://app.hackthebox.com")
	req.Header.Set("Referer", "https://app.hackthebox.com/")

	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
	}

	return c.do(req)
}

func (c *Client) do(req *http.Request) (*http.Response, error) {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}

	if resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices {
		return resp, nil
	}

	defer resp.Body.Close()
	var payload struct {
		Message string `json:"message"`
		Error   string `json:"error"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&payload)

	message := strings.TrimSpace(payload.Message)
	if message == "" {
		message = strings.TrimSpace(payload.Error)
	}
	if message == "" {
		message = http.StatusText(resp.StatusCode)
	}

	return nil, &HTBAPIError{StatusCode: resp.StatusCode, Message: message}
}

// Get makes a GET request to the HTB API
func (c *Client) Get(ctx context.Context, endpoint string) (*http.Response, error) {
	return c.Request(ctx, http.MethodGet, endpoint, nil)
}

// Post makes a POST request to the HTB API (v4)
func (c *Client) Post(ctx context.Context, endpoint string, body interface{}) (*http.Response, error) {
	return c.Request(ctx, http.MethodPost, endpoint, body)
}

// PostV5 makes a POST request to the HTB API v5 base URL.
func (c *Client) PostV5(ctx context.Context, endpoint string, body interface{}) (*http.Response, error) {
	return c.RequestV5(ctx, http.MethodPost, endpoint, body)
}

// PostV5WithParsing POSTs to v5 and parses JSON.
func (c *Client) PostV5WithParsing(ctx context.Context, endpoint string, body interface{}, field string) (interface{}, error) {
	resp, err := c.PostV5(ctx, endpoint, body)
	if err != nil {
		return nil, err
	}
	return c.ParseResponse(resp, field)
}

// GetV5 makes a GET request to the HTB API v5 base URL.
func (c *Client) GetV5(ctx context.Context, endpoint string) (*http.Response, error) {
	return c.RequestV5(ctx, http.MethodGet, endpoint, nil)
}

// GetExperience makes a GET request to the HTB Experience API.
func (c *Client) GetExperience(ctx context.Context, endpoint string) (*http.Response, error) {
	return c.RequestExperience(ctx, http.MethodGet, endpoint, nil)
}

// GetV5WithParsing GETs from v5 and parses JSON.
func (c *Client) GetV5WithParsing(ctx context.Context, endpoint, field string) (interface{}, error) {
	resp, err := c.GetV5(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	return c.ParseResponse(resp, field)
}

// GetExperienceWithParsing GETs from the Experience API and parses JSON.
func (c *Client) GetExperienceWithParsing(ctx context.Context, endpoint, field string) (interface{}, error) {
	resp, err := c.GetExperience(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	return c.ParseResponse(resp, field)
}

// PostEmpty posts with an empty body (Content-Length: 0). Some HTB endpoints
// (e.g. /challenge/start/vm/{id}) require POST with no JSON body.
func (c *Client) PostEmpty(ctx context.Context, endpoint string) (*http.Response, error) {
	url := c.config.GetHTBAPIURL(endpoint)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(nil))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "htb-mcp-server/1.0")
	req.Header.Set("Authorization", "Bearer "+c.config.HTBToken)
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Origin", "https://app.hackthebox.com")
	req.Header.Set("Referer", "https://app.hackthebox.com/")
	req.Header.Set("Content-Length", "0")
	return c.do(req)
}

// PostEmptyWithParsing POSTs empty body and parses JSON.
func (c *Client) PostEmptyWithParsing(ctx context.Context, endpoint, field string) (interface{}, error) {
	resp, err := c.PostEmpty(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	return c.ParseResponse(resp, field)
}

// ParseResponse parses a JSON response and extracts a specific field.
// Handles both top-level objects and arrays.
func (c *Client) ParseResponse(resp *http.Response, field string) (interface{}, error) {
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Try parsing as object first
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		// Try parsing as array (some endpoints return top-level arrays)
		var arrayResult []interface{}
		if err2 := json.Unmarshal(body, &arrayResult); err2 != nil {
			return nil, fmt.Errorf("failed to parse JSON response: %w", err)
		}
		// Arrays don't support field extraction
		return arrayResult, nil
	}

	if field == "" {
		return result, nil
	}

	value, ok := result[field]
	if !ok {
		return nil, fmt.Errorf("response is missing expected field %q", field)
	}

	return value, nil
}

// GetWithParsing performs a GET request and parses the response
func (c *Client) GetWithParsing(ctx context.Context, endpoint, field string) (interface{}, error) {
	resp, err := c.Get(ctx, endpoint)
	if err != nil {
		return nil, err
	}

	return c.ParseResponse(resp, field)
}

// PostWithParsing performs a POST request and parses the response
func (c *Client) PostWithParsing(ctx context.Context, endpoint string, body interface{}, field string) (interface{}, error) {
	resp, err := c.Post(ctx, endpoint, body)
	if err != nil {
		return nil, err
	}

	return c.ParseResponse(resp, field)
}

// HealthCheck verifies the HTB API connection and token validity
func (c *Client) HealthCheck(ctx context.Context) error {
	resp, err := c.Get(ctx, "/user/info")
	if err != nil {
		return fmt.Errorf("HTB API health check failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTB API health check failed with status: %d", resp.StatusCode)
	}

	return nil
}
