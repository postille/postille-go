package postille

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// DefaultBaseURL is the default base URL for the Postille data plane API.
const DefaultBaseURL = "https://api.postille.io"

// Client is the data plane client for the Postille API.
type Client struct {
	baseURL    string
	httpClient *http.Client
	secretKey  string
	version    string

	Interactions *InteractionsService
	Entities     *EntitiesService
	Actors       *ActorsService
	Tokens       *TokensService
	Reactions    *ReactionsService
	Moderation   *ModerationService
	Events       *EventsService
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL sets the base URL for API requests.
func WithBaseURL(url string) Option { return func(c *Client) { c.baseURL = url } }

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(hc *http.Client) Option { return func(c *Client) { c.httpClient = hc } }

// WithVersion sets the API version header.
func WithVersion(v string) Option { return func(c *Client) { c.version = v } }

// NewClient creates a new data plane Client.
func NewClient(secretKey string, opts ...Option) *Client {
	c := &Client{
		baseURL:    DefaultBaseURL,
		httpClient: http.DefaultClient,
		secretKey:  secretKey,
		version:    "2025-03-01",
	}
	for _, opt := range opts {
		opt(c)
	}
	c.Interactions = &InteractionsService{client: c}
	c.Entities = &EntitiesService{client: c}
	c.Actors = &ActorsService{client: c}
	c.Tokens = &TokensService{client: c}
	c.Reactions = &ReactionsService{client: c}
	c.Moderation = &ModerationService{client: c}
	c.Events = &EventsService{client: c}
	return c
}

// Interact is a convenience method to create an interaction on an entity.
func (c *Client) Interact(ctx context.Context, entityID string, params CreateInteractionParams) (*Interaction, error) {
	return c.Interactions.Create(ctx, entityID, params)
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

	req.Header.Set("Authorization", "Bearer "+c.secretKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Postille-Version", c.version)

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
