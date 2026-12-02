package commands

import (
	"context"

	"go.laravel.com/console"

	"app/actions"
)

// SyncProjects mirrors the main site's catalogue into this site's database.
type SyncProjects struct{}

func (*SyncProjects) Name() string { return "projects:sync" }
func (*SyncProjects) Description() string {
	return "Pull the catalogue from the main site's export API"
}

func (*SyncProjects) Run(ctx context.Context, c *console.Console) error {
	total, err := actions.SyncCatalogue(ctx)
	if err != nil {
		return err
	}

	c.Successf("Synced %d projects.", total)

	return nil
}
