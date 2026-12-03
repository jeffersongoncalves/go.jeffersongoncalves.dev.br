package actions

import (
	"context"
	"fmt"
	"maps"
	"strings"
	"time"

	"go.laravel.com/cache"

	"app/models"
	"app/services"
)

// SiteData is the main site's /api/export/site payload: its translated copy,
// the numbers behind /open-source, the /stack items and the /about content.
type SiteData struct {
	// Copy is the lang/site.php tree per short locale (pt/en/es/fr/de).
	Copy       map[string]map[string]any `json:"copy"`
	Stats      map[string]any            `json:"stats"`
	Social     map[string]string         `json:"social"`
	Timeline   []map[string]any          `json:"timeline"`
	Education  []map[string]any          `json:"education"`
	Principles []map[string]any          `json:"principles"`
	// McpBody is the /developers/mcp guide as sanitized HTML per short locale.
	McpBody map[string]string `json:"mcp_body"`
}

// Site returns the export, fresh for an hour and served stale for up to a
// week while it refreshes, so the main site going down never blanks a page.
func Site(ctx context.Context) (SiteData, error) {
	return cache.Flexible(ctx, "export:site", time.Hour, 7*24*time.Hour, func(ctx context.Context) (SiteData, error) {
		site, err := services.From(ctx).Export.GetJSON[SiteData](ctx, "/api/export/site")
		if err != nil {
			return SiteData{}, fmt.Errorf("fetch site export: %w", err)
		}

		return site, nil
	})
}

// CopyFor returns the named copy sections in the locale, each filled from
// English where the locale lacks a key.
func (s SiteData) CopyFor(locale string, sections ...string) map[string]map[string]any {
	short := strings.ToLower(models.Locale(locale)[:2])
	out := make(map[string]map[string]any, len(sections))
	for _, section := range sections {
		merged := map[string]any{}
		if english, ok := s.Copy["en"][section].(map[string]any); ok {
			maps.Copy(merged, english)
		}
		if local, ok := s.Copy[short][section].(map[string]any); ok {
			maps.Copy(merged, local)
		}
		out[section] = merged
	}

	return out
}

// Heading returns a section's title and lede in the locale. A failed export
// leaves them blank rather than failing a page whose list still renders.
func Heading(ctx context.Context, locale, section string) (title, lede string) {
	site, _ := Site(ctx)
	text := site.CopyFor(locale, section)[section]

	return Text(text, "title"), Text(text, "sub")
}

// Text reads one string from a copy section, or "" when it is missing.
func Text(section map[string]any, key string) string {
	text, _ := section[key].(string)

	return text
}
