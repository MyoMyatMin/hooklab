package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createHooklabTables(ctx context.Context) error {
	if err := schema.Create(ctx, "hook_endpoints", func(t *schema.Blueprint) {
		t.ID()
		t.String("name")
		t.String("token").Unique()
		t.Timestamps()
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "hook_requests", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("hook_endpoint_id").Constrained().CascadeOnDelete()
		t.String("method")
		t.Text("path")
		t.Text("headers")
		t.Text("query_data")
		t.Text("body")
		t.String("body_encoding")
		t.Integer("body_size")
		t.Timestamps()
		t.Index("hook_endpoint_id", "id")
	})
}
