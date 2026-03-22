package controlplane

import "time"

// Project represents a Postille project.
type Project struct {
	ID        string        `json:"id"`
	AccountID string        `json:"account_id"`
	Name      string        `json:"name"`
	Tier      string        `json:"tier"`
	Config    ProjectConfig `json:"config"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

// ProjectConfig holds project-level configuration.
type ProjectConfig struct {
	MaxThreadDepth           int    `json:"maxThreadDepth"`
	BodyFormat               string `json:"bodyFormat"`
	ErasureMode              string `json:"erasureMode"`
	BodyRetentionOnAnonymise bool   `json:"bodyRetentionOnAnonymise"`
}

// APIKey represents an API key for a project.
type APIKey struct {
	ID        string     `json:"id"`
	ProjectID string     `json:"project_id"`
	KeyPrefix string     `json:"key_prefix"`
	KeyType   string     `json:"key_type"`
	Name      *string    `json:"name"`
	CreatedAt time.Time  `json:"created_at"`
	RevokedAt *time.Time `json:"revoked_at"`
}

// APIKeyWithSecret is an API key with its raw secret, returned only on creation.
type APIKeyWithSecret struct {
	APIKey
	Key string `json:"key"`
}

// WebhookEndpoint represents a webhook endpoint configuration.
type WebhookEndpoint struct {
	ID         string    `json:"id"`
	ProjectID  string    `json:"project_id"`
	URL        string    `json:"url"`
	EventTypes []string  `json:"event_types"`
	Enabled    bool      `json:"enabled"`
	CreatedAt  time.Time `json:"created_at"`
}

// ModerationRule represents an automated moderation rule.
type ModerationRule struct {
	ID         string         `json:"id"`
	ProjectID  string         `json:"project_id"`
	Name       string         `json:"name"`
	Conditions map[string]any `json:"conditions"`
	Action     string         `json:"action"`
	Enabled    bool           `json:"enabled"`
	Priority   int            `json:"priority"`
	CreatedAt  time.Time      `json:"created_at"`
}

// ActorBan represents a ban on an actor.
type ActorBan struct {
	ID        string     `json:"id"`
	ProjectID string     `json:"project_id"`
	ActorID   string     `json:"actor_id"`
	Reason    *string    `json:"reason"`
	ExpiresAt *time.Time `json:"expires_at"`
	CreatedAt time.Time  `json:"created_at"`
}
