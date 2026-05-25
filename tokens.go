package postille

import "context"

// TokensService handles client token generation.
type TokensService struct {
	client *Client
}

// CreateTokenParams are the parameters for creating a client token.
type CreateTokenParams struct {
	ActorID    string   `json:"actor_id"`
	EntityIDs  []string `json:"entity_ids,omitempty"`
	Scopes     []string `json:"scopes,omitempty"`
	ExpiresIn  int      `json:"expires_in,omitempty"`
}

// Token represents a client token.
type Token struct {
	Token     string `json:"token"`
	ExpiresAt string `json:"expires_at"`
}

// Create creates a new client token.
func (s *TokensService) Create(ctx context.Context, params CreateTokenParams) (*Token, error) {
	var resp struct {
		Data Token `json:"data"`
	}
	err := s.client.do(ctx, "POST", "/tokens", params, &resp)
	if err != nil {
		return nil, err
	}
	return &resp.Data, nil
}
