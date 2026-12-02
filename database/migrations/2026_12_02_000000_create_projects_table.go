package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProjectsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "projects", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("remote_id").Unique()
		table.String("slug").Unique()
		table.String("name")
		table.String("repo").Nullable()
		table.String("category").Index()
		table.JSON("title")
		table.String("language").Nullable()
		table.JSON("topics")
		table.JSON("versions")
		table.BigInteger("stars").Default(0)
		table.BigInteger("downloads").Default(0)
		table.String("downloads_label").Nullable()
		table.String("license").Nullable()
		table.String("github_url").Nullable()
		table.String("packagist_url").Nullable()
		table.String("npm_url").Nullable()
		table.String("docs_url").Nullable()
		table.String("demo_url").Nullable()
		table.Boolean("featured").Default(false)
		table.Boolean("mine").Default(false)
		table.Boolean("indexable").Default(false)
		table.Timestamp("published_at").Nullable()
		table.Text("readme").Nullable()
		table.Timestamp("readme_fetched_at").Nullable()
		table.Timestamp("synced_at")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "categories", func(table *schema.Blueprint) {
		table.ID()
		table.String("value").Unique()
		table.JSON("labels")
		table.BigInteger("projects").Default(0)
	})
}
