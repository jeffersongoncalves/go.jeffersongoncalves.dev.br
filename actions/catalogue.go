package actions

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

// ReadmeTTL is how long a fetched README is served before it is fetched again.
const ReadmeTTL = 24 * time.Hour

type exportPage struct {
	Data       []exportProject              `json:"data"`
	NextAfter  *int64                       `json:"next_after"`
	Categories map[string]map[string]string `json:"categories"`
}

type exportProject struct {
	ID             int64      `json:"id"`
	Slug           string     `json:"slug"`
	Name           string     `json:"name"`
	Repo           *string    `json:"repo"`
	Category       string     `json:"category"`
	Title          localized  `json:"title"`
	Language       *string    `json:"language"`
	Topics         []string   `json:"topics"`
	Versions       []string   `json:"versions"`
	Stars          int64      `json:"stars"`
	Downloads      int64      `json:"downloads"`
	DownloadsLabel *string    `json:"downloads_label"`
	License        *string    `json:"license"`
	GithubURL      *string    `json:"github_url"`
	PackagistURL   *string    `json:"packagist_url"`
	NpmURL         *string    `json:"npm_url"`
	DocsURL        *string    `json:"docs_url"`
	DemoURL        *string    `json:"demo_url"`
	Featured       bool       `json:"featured"`
	Mine           bool       `json:"mine"`
	Indexable      bool       `json:"indexable"`
	PublishedAt    *time.Time `json:"published_at"`
	Content        localized  `json:"content"`
}

// localized is a short-locale map that PHP encodes as [] when empty.
type localized map[string]string

func (l *localized) UnmarshalJSON(data []byte) error {
	if string(data) == "[]" {
		*l = localized{}
		return nil
	}

	return json.Unmarshal(data, (*map[string]string)(l))
}

var syncedColumns = []string{
	"slug", "name", "repo", "category", "title", "language", "topics", "versions", "stars", "downloads",
	"downloads_label", "license", "github_url", "packagist_url", "npm_url", "docs_url", "demo_url",
	"featured", "mine", "indexable", "published_at", "content", "synced_at",
}

// SyncCatalogue pulls every published row (catalogue, editorial and links) from the main site's export API,
// upserts it and deletes the rows the main site no longer publishes.
func SyncCatalogue(ctx context.Context) (int, error) {
	export := services.From(ctx).Export
	startedAt := date.Now(ctx)
	after := int64(0)
	total := 0
	var labels map[string]map[string]string

	for {
		page, err := export.QueryParam("after", strconv.FormatInt(after, 10)).QueryParam("scope", "all").
			GetJSON[exportPage](ctx, "/api/export/projects")
		if err != nil {
			return total, fmt.Errorf("fetch export page after %d: %w", after, err)
		}

		if err := upsertProjects(ctx, page.Data, startedAt); err != nil {
			return total, err
		}

		total += len(page.Data)
		labels = page.Categories

		if page.NextAfter == nil {
			break
		}
		after = *page.NextAfter
	}

	if _, err := model.Query[models.Project]().Where("synced_at", "<", startedAt).Delete(ctx); err != nil {
		return total, fmt.Errorf("delete stale projects: %w", err)
	}

	return total, syncCategories(ctx, labels)
}

// Readme returns the project's README HTML, refetching it from the main site
// once the cached copy is older than ReadmeTTL; a failed fetch serves the stale copy.
func Readme(ctx context.Context, project models.Project) (*string, error) {
	now := date.Now(ctx)
	if project.ReadmeFetchedAt != nil && now.Sub(*project.ReadmeFetchedAt) < ReadmeTTL {
		return project.Readme, nil
	}

	body, err := services.From(ctx).Export.
		GetJSON[struct {
		HTML *string `json:"html"`
	}](ctx, "/api/export/projects/"+project.Slug+"/readme")
	if err != nil {
		return project.Readme, nil
	}

	if err := model.Update(ctx, &project, db.Values{"readme": body.HTML, "readme_fetched_at": now}); err != nil {
		return nil, fmt.Errorf("store readme: %w", err)
	}

	return body.HTML, nil
}

func upsertProjects(ctx context.Context, rows []exportProject, syncedAt time.Time) error {
	if len(rows) == 0 {
		return nil
	}

	projects := make([]models.Project, 0, len(rows))
	for _, row := range rows {
		projects = append(projects, models.Project{
			RemoteID:       row.ID,
			Slug:           row.Slug,
			Name:           row.Name,
			Repo:           row.Repo,
			Category:       row.Category,
			Title:          db.JSON[map[string]string]{V: row.Title},
			Content:        &db.JSON[map[string]string]{V: row.Content},
			Language:       row.Language,
			Topics:         db.JSON[[]string]{V: row.Topics},
			Versions:       db.JSON[[]string]{V: row.Versions},
			Stars:          row.Stars,
			Downloads:      row.Downloads,
			DownloadsLabel: row.DownloadsLabel,
			License:        row.License,
			GithubURL:      row.GithubURL,
			PackagistURL:   row.PackagistURL,
			NpmURL:         row.NpmURL,
			DocsURL:        row.DocsURL,
			DemoURL:        row.DemoURL,
			Featured:       row.Featured,
			Mine:           row.Mine,
			Indexable:      row.Indexable,
			PublishedAt:    row.PublishedAt,
			SyncedAt:       syncedAt,
		})
	}

	if _, err := model.Upsert(ctx, projects, []string{"remote_id"}, syncedColumns...); err != nil {
		return fmt.Errorf("upsert projects: %w", err)
	}

	return nil
}

func syncCategories(ctx context.Context, labels map[string]map[string]string) error {
	categories := make([]models.Category, 0, len(labels))
	for value, byLocale := range labels {
		count, err := model.Query[models.Project]().WhereEq("category", value).Count(ctx)
		if err != nil {
			return fmt.Errorf("count %s projects: %w", value, err)
		}

		categories = append(categories, models.Category{
			Value:    value,
			Labels:   db.JSON[map[string]string]{V: byLocale},
			Projects: int64(count),
		})
	}

	if len(categories) == 0 {
		return nil
	}

	if _, err := model.Upsert(ctx, categories, []string{"value"}, "labels", "projects"); err != nil {
		return fmt.Errorf("upsert categories: %w", err)
	}

	return nil
}
