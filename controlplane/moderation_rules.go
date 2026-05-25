package controlplane

import "context"

// ModerationRulesService handles moderation rule operations.
type ModerationRulesService struct {
	client *Client
}

// CreateModerationRuleParams are the parameters for creating a moderation rule.
type CreateModerationRuleParams struct {
	ProjectID  string         `json:"project_id"`
	Name       string         `json:"name"`
	Conditions map[string]any `json:"conditions"`
	Action     string         `json:"action"`
	Enabled    *bool          `json:"enabled,omitempty"`
	Priority   *int           `json:"priority,omitempty"`
}

// UpdateModerationRuleParams are the parameters for updating a moderation rule.
type UpdateModerationRuleParams struct {
	Name       *string        `json:"name,omitempty"`
	Conditions map[string]any `json:"conditions,omitempty"`
	Action     *string        `json:"action,omitempty"`
	Enabled    *bool          `json:"enabled,omitempty"`
	Priority   *int           `json:"priority,omitempty"`
}

// Create creates a new moderation rule.
func (s *ModerationRulesService) Create(ctx context.Context, params CreateModerationRuleParams) (*ModerationRule, error) {
	var resp struct {
		Data ModerationRule `json:"data"`
	}
	err := s.client.do(ctx, "POST", "/projects/"+params.ProjectID+"/moderation-rules", params, &resp)
	if err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// List lists moderation rules for a project.
func (s *ModerationRulesService) List(ctx context.Context, projectID string) ([]ModerationRule, error) {
	var resp struct {
		Data []ModerationRule `json:"data"`
	}
	err := s.client.do(ctx, "GET", "/projects/"+projectID+"/moderation-rules", nil, &resp)
	if err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// Update updates a moderation rule.
func (s *ModerationRulesService) Update(ctx context.Context, projectID string, ruleID string, params UpdateModerationRuleParams) (*ModerationRule, error) {
	var resp struct {
		Data ModerationRule `json:"data"`
	}
	err := s.client.do(ctx, "PATCH", "/projects/"+projectID+"/moderation-rules/"+ruleID, params, &resp)
	if err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// Delete deletes a moderation rule.
func (s *ModerationRulesService) Delete(ctx context.Context, projectID string, ruleID string) error {
	return s.client.do(ctx, "DELETE", "/projects/"+projectID+"/moderation-rules/"+ruleID, nil, nil)
}
