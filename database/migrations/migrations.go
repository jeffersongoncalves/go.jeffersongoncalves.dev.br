package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_02_000000_create_projects_table", Run: createProjectsTable},
	{Name: "2026_12_03_000000_add_content_to_projects_table", Run: addContentToProjectsTable},
	{Name: "2026_12_03_000001_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_03_000002_widen_project_text_columns", Run: widenProjectTextColumns},
}
