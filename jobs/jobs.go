package jobs

import (
	"context"

	"app/actions"
)

var All = []any{
	SyncCatalogue{},
}

// SyncCatalogue mirrors the main site's export into the database on a queue worker.
type SyncCatalogue struct{}

func (SyncCatalogue) JobName() string { return "catalogue.sync" }

func (SyncCatalogue) Handle(ctx context.Context) error {
	_, err := actions.SyncCatalogue(ctx)

	return err
}
