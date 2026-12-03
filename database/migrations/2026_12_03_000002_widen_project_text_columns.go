package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Link and news rows carry URLs, slugs and names past Postgres's varchar(255).
func widenProjectTextColumns(ctx context.Context) error {
	return schema.Alter(ctx, "projects", func(table *schema.Blueprint) {
		table.Text("slug").Change()
		table.Text("name").Change()
		for _, column := range []string{"repo", "language", "downloads_label", "license", "github_url", "packagist_url", "npm_url", "docs_url", "demo_url"} {
			table.Text(column).Nullable().Change()
		}
	})
}
