package postille_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	postille "github.com/postille/postille-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInteractions_Create(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Contains(t, r.URL.Path, "/entities/ent_1/interactions")
		assert.Equal(t, "Bearer sk_test", r.Header.Get("Authorization"))
		assert.Equal(t, "2025-03-01", r.Header.Get("Postille-Version"))

		json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id": "int_123", "type": "comment", "body": "Hello",
				"entity_id": "ent_1", "actor_id": "act_1",
			},
		})
	}))
	defer server.Close()

	client := postille.NewClient("sk_test", postille.WithBaseURL(server.URL))
	result, err := client.Interactions.Create(context.Background(), "ent_1", postille.CreateInteractionParams{
		ActorID: "act_1", Type: postille.TypeComment, Body: "Hello",
	})
	require.NoError(t, err)
	assert.Equal(t, "int_123", result.ID)
	assert.Equal(t, "Hello", result.Body)
	assert.Equal(t, postille.InteractionType("comment"), result.Type)
}

func TestInteractions_Get(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "/interactions/int_123", r.URL.Path)

		json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id": "int_123", "type": "comment", "body": "Hello",
				"entity_id": "ent_1", "actor_id": "act_1",
			},
		})
	}))
	defer server.Close()

	client := postille.NewClient("sk_test", postille.WithBaseURL(server.URL))
	result, err := client.Interactions.Get(context.Background(), "int_123")
	require.NoError(t, err)
	assert.Equal(t, "int_123", result.ID)
}

func TestInteractions_List(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "/entities/ent_1/interactions", r.URL.Path)

		json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"id": "int_1", "type": "comment", "body": "First"},
				{"id": "int_2", "type": "comment", "body": "Second"},
			},
			"cursor":   "cur_abc",
			"has_more": true,
		})
	}))
	defer server.Close()

	client := postille.NewClient("sk_test", postille.WithBaseURL(server.URL))
	page, err := client.Interactions.List(context.Background(), "ent_1")
	require.NoError(t, err)
	assert.Len(t, page.Data, 2)
	assert.Equal(t, "cur_abc", page.Cursor)
	assert.True(t, page.HasMore)
}

func TestInteractions_Delete(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "DELETE", r.Method)
		assert.Equal(t, "/interactions/int_123", r.URL.Path)
		w.WriteHeader(204)
	}))
	defer server.Close()

	client := postille.NewClient("sk_test", postille.WithBaseURL(server.URL))
	err := client.Interactions.Delete(context.Background(), "int_123")
	require.NoError(t, err)
}

func TestClient_Interact(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id": "int_456", "type": "note", "body": "Quick note",
				"entity_id": "ent_2", "actor_id": "act_1",
			},
		})
	}))
	defer server.Close()

	client := postille.NewClient("sk_test", postille.WithBaseURL(server.URL))
	result, err := client.Interact(context.Background(), "ent_2", postille.CreateInteractionParams{
		ActorID: "act_1", Type: postille.TypeNote, Body: "Quick note",
	})
	require.NoError(t, err)
	assert.Equal(t, "int_456", result.ID)
}

func TestClient_APIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]any{"type": "not_found", "message": "Not found", "status": 404},
		})
	}))
	defer server.Close()

	client := postille.NewClient("sk_test", postille.WithBaseURL(server.URL))
	_, err := client.Interactions.Get(context.Background(), "nonexistent")
	require.Error(t, err)
	assert.True(t, postille.IsNotFound(err))
	assert.Contains(t, err.Error(), "not_found")
}

func TestClient_RateLimited(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(429)
		json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]any{"type": "rate_limited", "message": "Too many requests", "status": 429},
		})
	}))
	defer server.Close()

	client := postille.NewClient("sk_test", postille.WithBaseURL(server.URL))
	_, err := client.Interactions.Get(context.Background(), "int_1")
	require.Error(t, err)
	assert.True(t, postille.IsRateLimited(err))
}

func TestClient_Forbidden(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(403)
		json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]any{"type": "forbidden", "message": "Access denied", "status": 403},
		})
	}))
	defer server.Close()

	client := postille.NewClient("sk_test", postille.WithBaseURL(server.URL))
	_, err := client.Interactions.Get(context.Background(), "int_1")
	require.Error(t, err)
	assert.True(t, postille.IsForbidden(err))
}

func TestClient_WithOptions(t *testing.T) {
	customHTTP := &http.Client{}
	client := postille.NewClient("sk_test",
		postille.WithBaseURL("https://custom.api.example.com"),
		postille.WithHTTPClient(customHTTP),
		postille.WithVersion("2025-06-01"),
	)
	assert.NotNil(t, client)
	assert.NotNil(t, client.Interactions)
	assert.NotNil(t, client.Entities)
	assert.NotNil(t, client.Actors)
	assert.NotNil(t, client.Tokens)
	assert.NotNil(t, client.Reactions)
	assert.NotNil(t, client.Moderation)
	assert.NotNil(t, client.Events)
}
