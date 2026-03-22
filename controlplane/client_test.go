package controlplane_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/postille/postille-go/controlplane"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProjects_Get(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "/projects/proj_1", r.URL.Path)
		assert.Equal(t, "Bearer mk_test", r.Header.Get("Authorization"))

		json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id": "proj_1", "account_id": "acct_1", "name": "My Project", "tier": "pro",
				"config": map[string]any{
					"maxThreadDepth": 5, "bodyFormat": "markdown",
					"erasureMode": "soft", "bodyRetentionOnAnonymise": false,
				},
			},
		})
	}))
	defer server.Close()

	client := controlplane.NewClient("mk_test", controlplane.WithBaseURL(server.URL))
	proj, err := client.Projects.Get(context.Background(), "proj_1")
	require.NoError(t, err)
	assert.Equal(t, "proj_1", proj.ID)
	assert.Equal(t, "My Project", proj.Name)
	assert.Equal(t, 5, proj.Config.MaxThreadDepth)
}

func TestProjects_List(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "/projects", r.URL.Path)

		json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"id": "proj_1", "name": "Project 1"},
				{"id": "proj_2", "name": "Project 2"},
			},
		})
	}))
	defer server.Close()

	client := controlplane.NewClient("mk_test", controlplane.WithBaseURL(server.URL))
	projects, err := client.Projects.List(context.Background())
	require.NoError(t, err)
	assert.Len(t, projects, 2)
}

func TestAPIKeys_Create(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Contains(t, r.URL.Path, "/projects/proj_1/api-keys")

		json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id": "key_1", "project_id": "proj_1", "key_prefix": "sk_live_",
				"key_type": "secret", "key": "sk_live_abc123",
			},
		})
	}))
	defer server.Close()

	client := controlplane.NewClient("mk_test", controlplane.WithBaseURL(server.URL))
	key, err := client.APIKeys.Create(context.Background(), controlplane.CreateAPIKeyParams{
		ProjectID: "proj_1", KeyType: "secret",
	})
	require.NoError(t, err)
	assert.Equal(t, "key_1", key.ID)
	assert.Equal(t, "sk_live_abc123", key.Key)
}

func TestAPIKeys_Revoke(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "DELETE", r.Method)
		assert.Equal(t, "/projects/proj_1/api-keys/key_1", r.URL.Path)
		w.WriteHeader(204)
	}))
	defer server.Close()

	client := controlplane.NewClient("mk_test", controlplane.WithBaseURL(server.URL))
	err := client.APIKeys.Revoke(context.Background(), "proj_1", "key_1")
	require.NoError(t, err)
}

func TestWebhooks_Create(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)

		json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id": "wh_1", "project_id": "proj_1",
				"url": "https://example.com/webhook", "event_types": []string{"interaction.created"},
				"enabled": true,
			},
		})
	}))
	defer server.Close()

	client := controlplane.NewClient("mk_test", controlplane.WithBaseURL(server.URL))
	wh, err := client.Webhooks.Create(context.Background(), controlplane.CreateWebhookParams{
		ProjectID: "proj_1", URL: "https://example.com/webhook", EventTypes: []string{"interaction.created"},
	})
	require.NoError(t, err)
	assert.Equal(t, "wh_1", wh.ID)
	assert.Equal(t, "https://example.com/webhook", wh.URL)
}

func TestModerationRules_Create(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)

		json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id": "rule_1", "project_id": "proj_1", "name": "Block spam",
				"conditions": map[string]any{"contains": "spam"},
				"action": "reject", "enabled": true, "priority": 1,
			},
		})
	}))
	defer server.Close()

	client := controlplane.NewClient("mk_test", controlplane.WithBaseURL(server.URL))
	rule, err := client.ModerationRules.Create(context.Background(), controlplane.CreateModerationRuleParams{
		ProjectID:  "proj_1",
		Name:       "Block spam",
		Conditions: map[string]any{"contains": "spam"},
		Action:     "reject",
	})
	require.NoError(t, err)
	assert.Equal(t, "rule_1", rule.ID)
	assert.Equal(t, "Block spam", rule.Name)
}

func TestActorManagement_Ban(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "/projects/proj_1/bans", r.URL.Path)

		json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id": "ban_1", "project_id": "proj_1", "actor_id": "act_bad",
				"reason": "Spamming",
			},
		})
	}))
	defer server.Close()

	reason := "Spamming"
	client := controlplane.NewClient("mk_test", controlplane.WithBaseURL(server.URL))
	ban, err := client.ActorManagement.Ban(context.Background(), "proj_1", controlplane.BanActorParams{
		ActorID: "act_bad", Reason: &reason,
	})
	require.NoError(t, err)
	assert.Equal(t, "ban_1", ban.ID)
	assert.Equal(t, "act_bad", ban.ActorID)
}

func TestClient_APIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(403)
		json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]any{"type": "forbidden", "message": "Access denied", "status": 403},
		})
	}))
	defer server.Close()

	client := controlplane.NewClient("mk_test", controlplane.WithBaseURL(server.URL))
	_, err := client.Projects.Get(context.Background(), "proj_1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "forbidden")
}

func TestClient_WithOptions(t *testing.T) {
	customHTTP := &http.Client{}
	client := controlplane.NewClient("mk_test",
		controlplane.WithBaseURL("https://custom.api.example.com"),
		controlplane.WithHTTPClient(customHTTP),
	)
	assert.NotNil(t, client)
	assert.NotNil(t, client.Projects)
	assert.NotNil(t, client.APIKeys)
	assert.NotNil(t, client.Webhooks)
	assert.NotNil(t, client.ModerationRules)
	assert.NotNil(t, client.ActorManagement)
}
