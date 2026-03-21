package postille

import "time"

// InteractionType represents the type of interaction.
type InteractionType string

const (
	TypeComment    InteractionType = "comment"
	TypeAnnotation InteractionType = "annotation"
	TypeReview     InteractionType = "review"
	TypeNote       InteractionType = "note"
)

// Interaction represents a user interaction on an entity.
type Interaction struct {
	ID          string          `json:"id"`
	ProjectID   string          `json:"project_id"`
	EntityID    string          `json:"entity_id"`
	ActorID     string          `json:"actor_id"`
	Type        InteractionType `json:"type"`
	Body        string          `json:"body"`
	BodyFormat  string          `json:"body_format"`
	Visibility  string          `json:"visibility"`
	ParentID    *string         `json:"parent_id"`
	ThreadDepth int             `json:"thread_depth"`
	Status      string          `json:"status"`
	Resolved    bool            `json:"resolved"`
	Reactions   []Reaction      `json:"reactions"`
	Mentions    []Mention       `json:"mentions"`
	Anchor      *Anchor         `json:"anchor,omitempty"`
	Rating      *Rating         `json:"rating,omitempty"`
	Metadata    map[string]any  `json:"metadata,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// Entity represents an entity that interactions are attached to.
type Entity struct {
	EntityID          string         `json:"entity_id"`
	ProjectID         string         `json:"project_id"`
	EntityType        *string        `json:"entity_type"`
	EntityLabel       *string        `json:"entity_label"`
	InteractionCounts map[string]int `json:"interaction_counts"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
}

// Actor represents a user or system actor.
type Actor struct {
	ActorID     string         `json:"actor_id"`
	ProjectID   string         `json:"project_id"`
	DisplayName *string        `json:"display_name"`
	AvatarURL   *string        `json:"avatar_url"`
	ActorType   *string        `json:"actor_type"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	Status      string         `json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

// Reaction represents a reaction on an interaction.
type Reaction struct {
	Type     string   `json:"type"`
	ActorIDs []string `json:"actor_ids"`
	Count    int      `json:"count"`
}

// Mention represents a mention of an actor within an interaction body.
type Mention struct {
	ActorID     string `json:"actor_id"`
	DisplayName string `json:"display_name"`
	Offset      int    `json:"offset"`
}

// Anchor represents a positional anchor for an annotation.
type Anchor struct {
	Type     string         `json:"type"`
	Selector map[string]any `json:"selector"`
}

// Rating represents a score-based rating.
type Rating struct {
	Score int `json:"score"`
	Scale int `json:"scale"`
}

// Event represents a lifecycle event in the system.
type Event struct {
	ID            string         `json:"id"`
	EventType     string         `json:"event_type"`
	ProjectID     string         `json:"project_id"`
	EntityID      string         `json:"entity_id"`
	ActorID       string         `json:"actor_id"`
	InteractionID *string        `json:"interaction_id"`
	Payload       map[string]any `json:"payload"`
	CreatedAt     time.Time      `json:"created_at"`
}

// InteractionPage represents a paginated list of interactions.
type InteractionPage struct {
	Data    []Interaction `json:"data"`
	Cursor  string        `json:"cursor"`
	HasMore bool          `json:"has_more"`
}
