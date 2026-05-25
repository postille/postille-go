package controlplane

import (
	"context"
	"time"
)

// ActorManagementService handles actor management operations (bans, etc.).
type ActorManagementService struct {
	client *Client
}

// BanActorParams are the parameters for banning an actor.
type BanActorParams struct {
	ActorID   string     `json:"actor_id"`
	Reason    *string    `json:"reason,omitempty"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// Ban bans an actor from a project.
func (s *ActorManagementService) Ban(ctx context.Context, projectID string, params BanActorParams) (*ActorBan, error) {
	var resp struct {
		Data ActorBan `json:"data"`
	}
	err := s.client.do(ctx, "POST", "/projects/"+projectID+"/bans", params, &resp)
	if err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListBans lists actor bans for a project.
func (s *ActorManagementService) ListBans(ctx context.Context, projectID string) ([]ActorBan, error) {
	var resp struct {
		Data []ActorBan `json:"data"`
	}
	err := s.client.do(ctx, "GET", "/projects/"+projectID+"/bans", nil, &resp)
	if err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// Unban removes a ban on an actor.
func (s *ActorManagementService) Unban(ctx context.Context, projectID string, banID string) error {
	return s.client.do(ctx, "DELETE", "/projects/"+projectID+"/bans/"+banID, nil, nil)
}
