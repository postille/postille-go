package controlplane

import "context"

// APIKeysService handles API key operations.
type APIKeysService struct {
	client *Client
}

// CreateAPIKeyParams are the parameters for creating an API key.
type CreateAPIKeyParams struct {
	ProjectID string  `json:"project_id"`
	KeyType   string  `json:"key_type"`
	Name      *string `json:"name,omitempty"`
}

// Create creates a new API key.
func (s *APIKeysService) Create(ctx context.Context, params CreateAPIKeyParams) (*APIKeyWithSecret, error) {
	var resp struct {
		Data APIKeyWithSecret `json:"data"`
	}
	err := s.client.do(ctx, "POST", "/projects/"+params.ProjectID+"/api-keys", params, &resp)
	if err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// List lists API keys for a project.
func (s *APIKeysService) List(ctx context.Context, projectID string) ([]APIKey, error) {
	var resp struct {
		Data []APIKey `json:"data"`
	}
	err := s.client.do(ctx, "GET", "/projects/"+projectID+"/api-keys", nil, &resp)
	if err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// Revoke revokes an API key.
func (s *APIKeysService) Revoke(ctx context.Context, projectID string, keyID string) error {
	return s.client.do(ctx, "DELETE", "/projects/"+projectID+"/api-keys/"+keyID, nil, nil)
}
