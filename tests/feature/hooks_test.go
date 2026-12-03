package feature_test

import (
	"app/models"
	"app/tests"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"testing"
)

func TestWebhookCapturePersistsRequest(t *testing.T) {
	client := tests.New(t)
	endpoint := models.HookEndpoint{Name: "Test endpoint", Token: "0123456789abcdef0123456789abcdef"}
	if err := model.Create(client.Context(), &endpoint); err != nil {
		t.Fatal(err)
	}
	client.PostJSON("/api/hook/"+endpoint.Token+"?source=test", map[string]string{"event": "created"}).AssertOK()
	client.AssertDatabaseHas("hook_requests", db.Values{"hook_endpoint_id": endpoint.ID, "method": "POST"})
}
func TestUnknownWebhookIsNotCaptured(t *testing.T) {
	client := tests.New(t)
	client.GetJSON("/api/hook/00000000000000000000000000000000").AssertNotFound()
	client.AssertDatabaseCount("hook_requests", 0)
}
