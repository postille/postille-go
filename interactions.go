package postille

import "context"

// InteractionsService handles interaction CRUD operations.
type InteractionsService struct {
	client *Client
}

// CreateInteractionParams are the parameters for creating an interaction.
type CreateInteractionParams struct {
	ActorID    string          `json:"actor_id"`
	Type       InteractionType `json:"type"`
	Body       string          `json:"body"`
	BodyFormat string          `json:"body_format,omitempty"`
	Visibility string          `json:"visibility,omitempty"`
	ParentID   *string         `json:"parent_id,omitempty"`
	Anchor     *Anchor         `json:"anchor,omitempty"`
	Rating     *Rating         `json:"rating,omitempty"`
	Metadata   map[string]any  `json:"metadata,omitempty"`
}

// UpdateInteractionParams are the parameters for updating an interaction.
type UpdateInteractionParams struct {
	Body       *string        `json:"body,omitempty"`
	BodyFormat *string        `json:"body_format,omitempty"`
	Visibility *string        `json:"visibility,omitempty"`
	Resolved   *bool          `json:"resolved,omitempty"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

// Create creates a new interaction on an entity.
func (s *InteractionsService) Create(ctx context.Context, entityID string, params CreateInteractionParams) (*Interaction, error) {
	var resp struct {
		Data Interaction `json:"data"`
	}
	err := s.client.do(ctx, "POST", "/entities/"+entityID+"/interactions", params, &resp)
	if err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// Get retrieves an interaction by ID.
func (s *InteractionsService) Get(ctx context.Context, interactionID string) (*Interaction, error) {
	var resp struct {
		Data Interaction `json:"data"`
	}
	err := s.client.do(ctx, "GET", "/interactions/"+interactionID, nil, &resp)
	if err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// List lists interactions for an entity.
func (s *InteractionsService) List(ctx context.Context, entityID string) (*InteractionPage, error) {
	var resp InteractionPage
	err := s.client.do(ctx, "GET", "/entities/"+entityID+"/interactions", nil, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// Update updates an interaction.
func (s *InteractionsService) Update(ctx context.Context, interactionID string, params UpdateInteractionParams) (*Interaction, error) {
	var resp struct {
		Data Interaction `json:"data"`
	}
	err := s.client.do(ctx, "PATCH", "/interactions/"+interactionID, params, &resp)
	if err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// Delete deletes an interaction.
func (s *InteractionsService) Delete(ctx context.Context, interactionID string) error {
	return s.client.do(ctx, "DELETE", "/interactions/"+interactionID, nil, nil)
}
