package controlplane

import "context"

// WebhooksService handles webhook endpoint operations.
type WebhooksService struct {
	client *Client
}

// CreateWebhookParams are the parameters for creating a webhook endpoint.
type CreateWebhookParams struct {
	ProjectID  string   `json:"project_id"`
	URL        string   `json:"url"`
	EventTypes []string `json:"event_types"`
	Enabled    *bool    `json:"enabled,omitempty"`
}

// UpdateWebhookParams are the parameters for updating a webhook endpoint.
type UpdateWebhookParams struct {
	URL        *string  `json:"url,omitempty"`
	EventTypes []string `json:"event_types,omitempty"`
	Enabled    *bool    `json:"enabled,omitempty"`
}

// Create creates a new webhook endpoint.
func (s *WebhooksService) Create(ctx context.Context, params CreateWebhookParams) (*WebhookEndpoint, error) {
	var resp struct {
		Data WebhookEndpoint `json:"data"`
	}
	err := s.client.do(ctx, "POST", "/projects/"+params.ProjectID+"/webhooks", params, &resp)
	if err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// List lists webhook endpoints for a project.
func (s *WebhooksService) List(ctx context.Context, projectID string) ([]WebhookEndpoint, error) {
	var resp struct {
		Data []WebhookEndpoint `json:"data"`
	}
	err := s.client.do(ctx, "GET", "/projects/"+projectID+"/webhooks", nil, &resp)
	if err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// Update updates a webhook endpoint.
func (s *WebhooksService) Update(ctx context.Context, projectID string, webhookID string, params UpdateWebhookParams) (*WebhookEndpoint, error) {
	var resp struct {
		Data WebhookEndpoint `json:"data"`
	}
	err := s.client.do(ctx, "PATCH", "/projects/"+projectID+"/webhooks/"+webhookID, params, &resp)
	if err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// Delete deletes a webhook endpoint.
func (s *WebhooksService) Delete(ctx context.Context, projectID string, webhookID string) error {
	return s.client.do(ctx, "DELETE", "/projects/"+projectID+"/webhooks/"+webhookID, nil, nil)
}
