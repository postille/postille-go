package controlplane

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// DefaultBaseURL is the default base URL for the Postille control plane API.
const DefaultBaseURL = "https://api.postille.dev"

// APIError represents an error response from the control plane API.
type APIError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
	Status  int    `json:"status"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("postille: %s (status %d): %s", e.Type, e.Status, e.Message)
}

// Client is the control plane client for the Postille API.
type Client struct {
	baseURL       string
	httpClient    *http.Client
	managementKey string

	Projects        *ProjectsService
	APIKeys         *APIKeysService
	Webhooks        *WebhooksService
	ModerationRules *ModerationRulesService
	ActorManagement *ActorManagementService
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL sets the base URL for API requests.
func WithBaseURL(url string) Option { return func(c *Client) { c.baseURL = url } }

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(hc *http.Client) Option { return func(c *Client) { c.httpClient = hc } }

// NewClient creates a new control plane Client.
func NewClient(managementKey string, opts ...Option) *Client {
	c := &Client{
		baseURL:       DefaultBaseURL,
		httpClient:    http.DefaultClient,
		managementKey: managementKey,
	}
	for _, opt := range opts {
		opt(c)
	}
	c.Projects = &ProjectsService{client: c}
	c.APIKeys = &APIKeysService{client: c}
	c.Webhooks = &WebhooksService{client: c}
	c.ModerationRules = &ModerationRulesService{client: c}
	c.ActorManagement = &ActorManagementService{client: c}
	return c
}

func (c *Client) do(ctx context.Context, method, path string, body any, result any) error {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("postille: marshal body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return fmt.Errorf("postille: create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.managementKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("postille: request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("postille: read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		var errResp struct {
			Error APIError `json:"error"`
		}
		if json.Unmarshal(respBody, &errResp) == nil && errResp.Error.Type != "" {
			errResp.Error.Status = resp.StatusCode
			return &errResp.Error
		}
		return &APIError{Type: "unknown", Message: string(respBody), Status: resp.StatusCode}
	}

	if result != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("postille: unmarshal response: %w", err)
		}
	}

	return nil
}
