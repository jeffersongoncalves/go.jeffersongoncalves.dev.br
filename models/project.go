package models

import (
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Locales the site serves, as URL prefixes; project titles are keyed by their short form.
var Locales = []string{"pt_BR", "en", "es", "fr", "de"}

// Locale returns the given locale when the site serves it, else English.
func Locale(locale string) string {
	if slices.Contains(Locales, locale) {
		return locale
	}

	return "en"
}

// PathLocale returns the locale a URL path starts with, else English.
func PathLocale(path string) string {
	return Locale(strings.SplitN(strings.TrimPrefix(path, "/"), "/", 2)[0])
}

// Project mirrors one catalogue row of the main site, refreshed by projects:sync.
type Project struct {
	ID              int64                       `json:"-"`
	RemoteID        int64                       `json:"id"`
	Slug            string                      `json:"slug"`
	Name            string                      `json:"name"`
	Repo            *string                     `json:"repo"`
	Category        string                      `json:"category"`
	Title           db.JSON[map[string]string]  `json:"title"`
	Language        *string                     `json:"language"`
	Topics          db.JSON[[]string]           `json:"topics"`
	Versions        db.JSON[[]string]           `json:"versions"`
	Stars           int64                       `json:"stars"`
	Downloads       int64                       `json:"downloads"`
	DownloadsLabel  *string                     `json:"downloads_label"`
	License         *string                     `json:"license"`
	GithubURL       *string                     `json:"github_url" db:"github_url"`
	PackagistURL    *string                     `json:"packagist_url" db:"packagist_url"`
	NpmURL          *string                     `json:"npm_url" db:"npm_url"`
	DocsURL         *string                     `json:"docs_url" db:"docs_url"`
	DemoURL         *string                     `json:"demo_url" db:"demo_url"`
	Featured        bool                        `json:"featured"`
	Mine            bool                        `json:"mine"`
	Indexable       bool                        `json:"indexable"`
	PublishedAt     *time.Time                  `json:"published_at"`
	Content         *db.JSON[map[string]string] `json:"-"`
	Readme          *string                     `json:"-"`
	ReadmeFetchedAt *time.Time                  `json:"-"`
	SyncedAt        time.Time                   `json:"-"`
}

// Category is a catalogue category with its label in every locale and its row count.
type Category struct {
	ID       int64                      `json:"-"`
	Value    string                     `json:"value"`
	Labels   db.JSON[map[string]string] `json:"labels"`
	Projects int64                      `json:"count"`
}

func (Category) TableName() string {
	return "categories"
}

// Catalogue queries the rows /projects serves, leaving out editorial posts and links.
func Catalogue() *model.Builder[Project] {
	return model.Query[Project]().WhereNotIn("category", NonCatalogue())
}
