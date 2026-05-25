package postille

import "context"

// ReactionsService handles reaction operations.
type ReactionsService struct {
	client *Client
}

// AddReactionParams are the parameters for adding a reaction.
type AddReactionParams struct {
	ActorID string `json:"actor_id"`
	Type    string `json:"type"`
}

// Add adds a reaction to an interaction.
func (s *ReactionsService) Add(ctx context.Context, interactionID string, params AddReactionParams) error {
	return s.client.do(ctx, "POST", "/interactions/"+interactionID+"/reactions", params, nil)
}

// Remove removes a reaction from an interaction.
func (s *ReactionsService) Remove(ctx context.Context, interactionID string, actorID string, reactionType string) error {
	return s.client.do(ctx, "DELETE", "/interactions/"+interactionID+"/reactions/"+reactionType+"/actors/"+actorID, nil, nil)
}
