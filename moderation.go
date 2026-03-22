package postille

import "context"

// ModerationService handles content moderation operations.
type ModerationService struct {
	client *Client
}

// ModerationDecision represents a moderation decision.
type ModerationDecision struct {
	InteractionID string `json:"interaction_id"`
	Action        string `json:"action"`
	Reason        string `json:"reason,omitempty"`
}

// ReportParams are the parameters for reporting an interaction.
type ReportParams struct {
	ActorID string `json:"actor_id"`
	Reason  string `json:"reason"`
}

// Report reports an interaction for moderation.
func (s *ModerationService) Report(ctx context.Context, interactionID string, params ReportParams) error {
	return s.client.do(ctx, "POST", "/interactions/"+interactionID+"/reports", params, nil)
}

// Approve approves a flagged interaction.
func (s *ModerationService) Approve(ctx context.Context, interactionID string) (*Interaction, error) {
	var resp struct {
		Data Interaction `json:"data"`
	}
	err := s.client.do(ctx, "POST", "/interactions/"+interactionID+"/approve", nil, &resp)
	if err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// Reject rejects a flagged interaction.
func (s *ModerationService) Reject(ctx context.Context, interactionID string) (*Interaction, error) {
	var resp struct {
		Data Interaction `json:"data"`
	}
	err := s.client.do(ctx, "POST", "/interactions/"+interactionID+"/reject", nil, &resp)
	if err != nil {
		return nil, err
	}
	return &resp.Data, nil
}
