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

// SectionCopy is a section's heading and lede, keyed by locale.
// ponytail: copied from the main site's lang/*/site.php until its export API ships site copy.
var SectionCopy = map[string]map[string][2]string{
	"articles": {
		"en":    {"Articles", "Interesting articles and links worth reading."},
		"pt_BR": {"Artigos", "Artigos e links interessantes que valem a pena ler."},
		"es":    {"Artículos", "Artículos y enlaces interesantes que vale la pena leer."},
		"fr":    {"Articles", "Articles et liens intéressants qui valent la lecture."},
		"de":    {"Artikel", "Interessante Artikel und Links, die es wert sind, gelesen zu werden."},
	},
	"news": {
		"en":    {"News", "Tech and market news worth following."},
		"pt_BR": {"Notícias", "Notícias de tecnologia e do mercado que vale a pena acompanhar."},
		"es":    {"Noticias", "Noticias de tecnología y del mercado que vale la pena seguir."},
		"fr":    {"Actualités", "Actualités tech et marché à suivre."},
		"de":    {"News", "Tech- und Marktnews, die sich lohnen."},
	},
	"blog": {
		"en":    {"Blog", "Posts I write about Laravel, Filament, PHP and running this site in production."},
		"pt_BR": {"Blog", "Posts que escrevo sobre Laravel, Filament, PHP e sobre manter este site em produção."},
		"es":    {"Blog", "Artículos que escribo sobre Laravel, Filament, PHP y sobre mantener este sitio en producción."},
		"fr":    {"Blog", "Les articles que j'écris sur Laravel, Filament, PHP et l'exploitation de ce site en production."},
		"de":    {"Blog", "Beiträge, die ich über Laravel, Filament, PHP und den Produktivbetrieb dieser Seite schreibe."},
	},
	"links": {
		"en":    {"Links", "Sites, YouTube channels, learning resources and lists worth following — curated, outside the code catalogue."},
		"pt_BR": {"Links", "Sites, canais do YouTube, recursos de aprendizado e listas que vale a pena acompanhar — selecionados, fora do catálogo de código."},
		"es":    {"Links", "Sitios, canales de YouTube, recursos de aprendizaje y listas que vale la pena seguir — seleccionados, fuera del catálogo de código."},
		"fr":    {"Liens", "Sites, chaînes YouTube, ressources d'apprentissage et listes qui valent la peine d'être suivies — sélectionnés, en dehors du catalogue de code."},
		"de":    {"Links", "Websites, YouTube-Kanäle, Lernressourcen und Listen, die es wert sind, verfolgt zu werden — kuratiert, außerhalb des Code-Katalogs."},
	},
}

// Copy returns a section's heading and lede in the locale.
func Copy(section, locale string) (title, lede string) {
	text := SectionCopy[section][Locale(locale)]

	return text[0], text[1]
}

// Translated picks the locale's entry of a short-code map (pt/en/...), falling back to English.
func Translated(values map[string]string, locale string) string {
	if value := values[strings.ToLower(Locale(locale)[:2])]; value != "" {
		return value
	}

	return values["en"]
}
