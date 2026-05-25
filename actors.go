package postille

import "context"

// ActorsService handles actor operations.
type ActorsService struct {
	client *Client
}

// UpsertActorParams are the parameters for upserting an actor.
type UpsertActorParams struct {
	DisplayName *string        `json:"display_name,omitempty"`
	AvatarURL   *string        `json:"avatar_url,omitempty"`
	ActorType   *string        `json:"actor_type,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}

// Get retrieves an actor by ID.
func (s *ActorsService) Get(ctx context.Context, actorID string) (*Actor, error) {
	var resp struct {
		Data Actor `json:"data"`
	}
	err := s.client.do(ctx, "GET", "/actors/"+actorID, nil, &resp)
	if err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// Upsert creates or updates an actor.
func (s *ActorsService) Upsert(ctx context.Context, actorID string, params UpsertActorParams) (*Actor, error) {
	var resp struct {
		Data Actor `json:"data"`
	}
	err := s.client.do(ctx, "PUT", "/actors/"+actorID, params, &resp)
	if err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// Delete deletes an actor.
func (s *ActorsService) Delete(ctx context.Context, actorID string) error {
	return s.client.do(ctx, "DELETE", "/actors/"+actorID, nil, nil)
}

// Anonymize anonymizes an actor, removing personal data.
func (s *ActorsService) Anonymize(ctx context.Context, actorID string) error {
	return s.client.do(ctx, "POST", "/actors/"+actorID+"/anonymize", nil, nil)
}
