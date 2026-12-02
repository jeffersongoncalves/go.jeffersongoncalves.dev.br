package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_02_000000_create_projects_table", Run: createProjectsTable},
}
