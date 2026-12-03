package models

import "strings"

// The export doesn't carry sections: these mirror the main site's
// ProjectCategory::editorialSection() and linksSection().
var (
	// EditorialSections maps each editorial section to its category.
	EditorialSections = map[string]string{"articles": "article", "news": "news", "blog": "post"}

	// LinkCategories lists the /links categories in the main site's order, each with its anchor.
	LinkCategories = []struct{ Category, Anchor string }{
		{"learning_resource", "learn"},
		{"awesome_list", "lists"},
		{"website", "sites"},
		{"youtube_channel", "watch"},
		{"youtube_video", "videos"},
	}
)

// NonCatalogue lists every category that lives outside /projects.
func NonCatalogue() []string {
	categories := make([]string, 0, len(EditorialSections)+len(LinkCategories))
	for _, category := range EditorialSections {
		categories = append(categories, category)
	}
	for _, link := range LinkCategories {
		categories = append(categories, link.Category)
	}

	return categories
}

// Section returns the URL section a category's rows are served under.
func Section(category string) string {
	for section, editorial := range EditorialSections {
		if category == editorial {
			return section
		}
	}
	for _, link := range LinkCategories {
		if category == link.Category {
			return "links"
		}
	}

	return "projects"
}

// Translated picks the locale's entry of a short-code map (pt/en/...), falling back to English.
func Translated(values map[string]string, locale string) string {
	if value := values[strings.ToLower(Locale(locale)[:2])]; value != "" {
		return value
	}

	return values["en"]
}
