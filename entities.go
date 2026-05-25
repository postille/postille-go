package postille

import "context"

// EntitiesService handles entity operations.
type EntitiesService struct {
	client *Client
}

// UpdateEntityParams are the parameters for updating an entity.
type UpdateEntityParams struct {
	EntityType  *string `json:"entity_type,omitempty"`
	EntityLabel *string `json:"entity_label,omitempty"`
}

// Get retrieves an entity by ID.
func (s *EntitiesService) Get(ctx context.Context, entityID string) (*Entity, error) {
	var resp struct {
		Data Entity `json:"data"`
	}
	err := s.client.do(ctx, "GET", "/entities/"+entityID, nil, &resp)
	if err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// Update updates an entity.
func (s *EntitiesService) Update(ctx context.Context, entityID string, params UpdateEntityParams) (*Entity, error) {
	var resp struct {
		Data Entity `json:"data"`
	}
	err := s.client.do(ctx, "PATCH", "/entities/"+entityID, params, &resp)
	if err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// Delete deletes an entity and all its interactions.
func (s *EntitiesService) Delete(ctx context.Context, entityID string) error {
	return s.client.do(ctx, "DELETE", "/entities/"+entityID, nil, nil)
}
