package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/jobs"
	"app/models"
	"app/tests"
)

func exportRow(id int64, slug, category string, mine bool, stars int64) map[string]any {
	return map[string]any{
		"id": id, "slug": slug, "name": slug, "repo": "jeffersongoncalves/" + slug, "category": category,
		"title": map[string]string{"en": "About " + slug, "pt": "Sobre " + slug}, "topics": []string{"laravel"},
		"versions": []string{}, "stars": stars, "downloads": 10, "featured": mine, "mine": mine, "indexable": mine,
		"github_url": "https://github.com/jeffersongoncalves/" + slug,
	}
}

// post is a blog post with its own body; link is an external site whose empty body PHP sends as [].
func post() map[string]any {
	row := exportRow(4, "hello-world", "post", true, 0)
	row["content"] = map[string]string{"en": "<p>Hello</p>", "pt": "<p>Olá</p>"}
	row["published_at"] = "2026-11-30T10:00:00Z"
	return row
}

func link() map[string]any {
	row := exportRow(5, "laravel-news", "website", false, 0)
	row["content"] = []any{}
	row["docs_url"] = "https://laravel-news.com"
	return row
}

// siteExport is a trimmed /api/export/site payload; pt lacks stack.sub to exercise the English fallback.
var siteExport = map[string]any{
	"copy": map[string]any{
		"en": map[string]any{
			"blog":      map[string]any{"title": "Blog", "sub": "Posts I write."},
			"links":     map[string]any{"title": "Links.", "sub": "Worth following."},
			"stack":     map[string]any{"title": "Technologies", "sub": "The tools.", "groups": map[string]any{"platform": "Platform"}},
			"os":        map[string]any{"page_title": "Open Source", "view_all_repos": "View all :count repositories"},
			"sponsors":  map[string]any{"sub": "Fund the work.", "github_sponsors": "GitHub Sponsors"},
			"nav":       map[string]any{"sponsors": "Sponsors", "about": "About"},
			"about":     map[string]any{"title_1": "Jefferson", "intro": "Full Stack for 12 years.", "experience": "experience", "experience_v": "12+ years"},
			"contact":   map[string]any{"title": "Contact", "sub": "Reach me."},
			"privacy":   map[string]any{"title": "Privacy policy", "sub": "What is collected.", "sections": []any{map[string]any{"h": "AdSense"}}},
			"mcp_guide": map[string]any{"title": "MCP Server", "setup_title": "Quick setup"},
		},
		"pt": map[string]any{
			"stack":   map[string]any{"title": "Tecnologias"},
			"privacy": map[string]any{"title": "Política de privacidade"},
		},
	},
	"timeline":   []any{map[string]any{"year": "2024", "title": map[string]string{"en": "Lead"}, "stack": []string{"Laravel"}, "parallel": false}},
	"education":  []any{map[string]any{"period": "2010", "title": map[string]string{"en": "BSc"}, "school": "Uni"}},
	"principles": []any{map[string]any{"title": map[string]string{"en": "Tests first"}}},
	"mcp_body":   map[string]string{"en": "<h2>Tools</h2>", "pt": "<h2>Ferramentas</h2>"},
	"stats": map[string]any{
		"repos": 516, "public_sponsors": 2,
		"contributions": map[string]any{"cells": []int{0, 1, 4}, "total": 900},
		"cards":         []any{map[string]any{"label_key": "os.repos", "target": 516}},
	},
	"social": map[string]string{
		"sponsors": "https://github.com/sponsors/x", "buymeacoffee": "https://buymeacoffee.com/x", "patreon": "https://patreon.com/x",
		"email": "me@example.com", "github": "https://github.com/x", "linkedin": "https://linkedin.com/in/x", "mastodon": "https://mastodon.social/@x", "x": "https://x.com/x",
	},
}

var labels = map[string]map[string]string{
	"filament_plugin": {"en": "Filament Plugin", "pt_BR": "Plugin Filament"},
	"laravel_package": {"en": "Laravel Package", "pt_BR": "Pacote Laravel"},
}

func firstPage() httpclienttest.Answer {
	return httpclienttest.JSON(map[string]any{
		"data":       []any{exportRow(1, "filament-a", "filament_plugin", true, 50), exportRow(2, "laravel-b", "laravel_package", false, 90)},
		"next_after": 2,
		"categories": labels,
	})
}

func fake(client *laraveltest.Client, afterZero ...httpclienttest.Answer) *httpclienttest.Fake {
	if len(afterZero) == 0 {
		afterZero = []httpclienttest.Answer{firstPage()}
	}

	return httpclienttest.New(client).
		Respond("main.test/api/export/projects?after=0&scope=all", httpclienttest.NewSequence(afterZero...)).
		Respond("main.test/api/export/projects?after=2&scope=all", httpclienttest.JSON(map[string]any{
			"data":       []any{exportRow(3, "filament-c", "filament_plugin", true, 5), post(), link()},
			"next_after": nil,
			"categories": labels,
		})).
		Respond("main.test/api/export/site", httpclienttest.JSON(siteExport)).
		Respond("main.test/api/export/projects/*/readme", httpclienttest.JSON(map[string]any{"html": "<h2>Install</h2>"}))
}

func seed(t *testing.T, client *laraveltest.Client) {
	t.Helper()

	fake(client)
	sync(t, client, 5)
}

func sync(t *testing.T, client *laraveltest.Client, want int) {
	t.Helper()

	total, err := actions.SyncCatalogue(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if total != want {
		t.Fatalf("synced %d projects, want %d", total, want)
	}
}

func TestSyncUpsertsEveryPageAndCountsCategories(t *testing.T) {
	client := tests.New(t)
	seed(t, client)

	count, err := model.Query[models.Project]().Count(client.Context())
	if err != nil || count != 5 {
		t.Fatalf("projects = %d (%v), want 5", count, err)
	}

	category, err := model.Query[models.Category]().WhereEq("value", "filament_plugin").First(client.Context())
	if err != nil || category.Projects != 2 {
		t.Fatalf("filament_plugin count = %d (%v), want 2", category.Projects, err)
	}
}

func TestQueuedSyncJobMirrorsTheCatalogue(t *testing.T) {
	client := tests.New(t)
	fake(client)

	if _, err := queue.Dispatch(client.Context(), jobs.SyncCatalogue{}); err != nil {
		t.Fatal(err)
	}

	count, err := model.Query[models.Project]().Count(client.Context())
	if err != nil || count != 5 {
		t.Fatalf("projects = %d (%v), want 5", count, err)
	}
}

func TestSyncDeletesRowsTheMainSiteDropped(t *testing.T) {
	client := tests.New(t)
	fake(client, firstPage(), httpclienttest.JSON(map[string]any{
		"data":       []any{exportRow(1, "filament-a", "filament_plugin", true, 50)},
		"next_after": nil,
		"categories": labels,
	}))
	sync(t, client, 5)

	client.Travel(time.Hour)
	sync(t, client, 1)

	slugs, err := model.Query[models.Project]().Pluck[string](client.Context(), "slug")
	if err != nil || len(slugs) != 1 || slugs[0] != "filament-a" {
		t.Fatalf("projects left = %v (%v), want [filament-a]", slugs, err)
	}
}

func TestBareRootRedirectsToThePreferredLocale(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().WithHeader("Accept-Language", "pt-BR,pt;q=0.9").Get("/").AssertRedirect("/pt_BR")
	tests.New(t).WithoutRedirects().Get("/").AssertRedirect("/en")
}

func TestHomeShowsFeaturedProjectsAndStats(t *testing.T) {
	client := tests.New(t)
	seed(t, client)

	client.Get("/en").
		AssertOK().
		AssertInertia("Home").
		AssertProp("locale", "en").
		AssertProp("stats.total", 3).
		AssertProp("stats.mine", 2).
		AssertProp("featured.0.slug", "filament-a")
}

func TestProjectsListsOwnProjectsByDefault(t *testing.T) {
	client := tests.New(t)
	seed(t, client)

	client.Get("/en/projects").
		AssertOK().
		AssertInertia("Projects/Index").
		AssertProp("projects.total", 2).
		AssertProp("projects.data.0.slug", "filament-a").
		AssertProp("filters.source", "own")

	client.Get("/en/projects?source=all&sort=stars").AssertProp("projects.total", 3).AssertProp("projects.data.0.slug", "laravel-b")
	client.Get("/en/projects?source=all&cat=laravel_package").AssertProp("projects.total", 1)
	client.Get("/en/projects?source=all&search=FILAMENT").AssertProp("projects.total", 2)
	client.Get("/en/projects?source=all&topic=laravel").AssertProp("projects.total", 3)
	client.Get("/en/projects?source=all&topic=nope").AssertProp("projects.total", 0)
}

func TestProjectPageDefersTheReadme(t *testing.T) {
	client := tests.New(t)
	seed(t, client)

	client.Get("/pt_BR/projects/filament-a").
		AssertOK().
		AssertInertia("Projects/Show").
		AssertProp("project.slug", "filament-a").
		AssertDeferred("readme").
		LoadDeferredProps().
		AssertProp("readme", "<h2>Install</h2>")
}

func TestUnknownProjectIsNotFound(t *testing.T) {
	client := tests.New(t)

	client.Get("/en/projects/missing").AssertNotFound()
	client.Get("/en/projects/feed").AssertNotFound()
	client.Get("/xx/projects").AssertNotFound()
}

func TestEditorialSectionListsNewestPostsAndFeedsThem(t *testing.T) {
	client := tests.New(t)
	seed(t, client)

	client.Get("/en/blog").
		AssertOK().
		AssertInertia("Editorial/Index").
		AssertProp("section", "blog").
		AssertProp("heading", "Blog").
		AssertProp("posts.total", 1).
		AssertProp("posts.data.0.slug", "hello-world")
	client.Get("/en/articles").AssertOK().AssertProp("posts.total", 0)

	client.Get("/pt_BR/blog/feed").
		AssertOK().
		AssertHeader("Content-Type", "application/rss+xml; charset=utf-8").
		AssertSee("<link>http://example.com/pt_BR/blog/hello-world</link>").
		AssertSee("<description>Sobre hello-world</description>")
}

func TestPostPageShowsItsBodyInTheLocale(t *testing.T) {
	client := tests.New(t)
	seed(t, client)

	client.Get("/pt_BR/blog/hello-world").
		AssertOK().
		AssertInertia("Projects/Show").
		AssertProp("section", "blog").
		AssertProp("content", "<p>Olá</p>").
		AssertProp("external", "https://github.com/jeffersongoncalves/hello-world")
}

func TestRowsRedirectToTheirCanonicalSection(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	seed(t, client)

	client.Get("/en/projects/hello-world").AssertStatus(301).AssertRedirect("/en/blog/hello-world")
	client.Get("/en/articles/laravel-news").AssertStatus(301).AssertRedirect("/en/links/laravel-news")
	client.Get("/en/links/filament-a").AssertStatus(301).AssertRedirect("/en/projects/filament-a")
}

func TestLinksGroupsExternalLinksBySection(t *testing.T) {
	client := tests.New(t)
	seed(t, client)

	client.Get("/en/links").
		AssertOK().
		AssertInertia("Links/Index").
		AssertProp("sections.0.anchor", "sites").
		AssertProp("sections.0.items.0.slug", "laravel-news")
	client.Get("/en/links/laravel-news").AssertOK().AssertProp("external", "https://laravel-news.com").AssertProp("content", "")
}

func TestPublicFilesAreServed(t *testing.T) {
	t.Chdir("../..") // public/ resolves against the working directory
	client := tests.New(t)

	client.Get("/favicon.ico").AssertOK()
	client.Get("/favicon-32x32.png").AssertOK()
	client.Get("/robots.txt").AssertOK().AssertSee("ai-train=no").AssertDontSee("Sitemap:")
}

func TestPagesCanonicalizeToTheMainSiteAndStayOutOfTheIndex(t *testing.T) {
	client := tests.New(t)
	seed(t, client)

	client.Get("/en/blog?page=2&sort=x").
		AssertOK().
		AssertSee(`rel="canonical" href="https://main.test/en/blog?page=2">`).
		AssertSee(`name="robots" content="noindex, follow">`)
	client.Get("/en/projects/filament-a").
		AssertOK().
		AssertSee(`rel="canonical" href="https://main.test/en/projects/filament-a">`).
		AssertSee(`name="robots" content="noindex, follow">`)
	client.Get("/en/projects/laravel-b").AssertOK().AssertSee(`name="robots" content="noindex, nofollow">`)
}

func TestLegacyUrlsRedirectToThePreferredLocale(t *testing.T) {
	client := tests.New(t).WithoutRedirects()

	client.WithHeader("Accept-Language", "de-DE").Get("/projects?cat=x").
		AssertStatus(301).
		AssertRedirect("/de/projects?cat=x").
		AssertHeader("Vary", "Accept-Language")
	tests.New(t).WithoutRedirects().Get("/blog/hello-world").AssertStatus(301).AssertRedirect("/en/blog/hello-world")
	tests.New(t).WithoutRedirects().Get("/developers/mcp").AssertStatus(301).AssertRedirect("/en/developers/mcp")
}

func TestSitemapListsEveryLocaleWithAlternates(t *testing.T) {
	client := tests.New(t)
	seed(t, client)

	client.Get("/sitemap.xml").
		AssertOK().
		AssertHeader("Content-Type", "application/xml; charset=utf-8").
		AssertSee("<loc>http://example.com/fr/privacy</loc>").
		AssertSee(`hreflang="pt-BR" href="http://example.com/pt_BR/projects/filament-a"`).
		AssertSee(`hreflang="x-default" href="http://example.com/en/blog/hello-world"`).
		AssertDontSee("laravel-b")
}

func TestLlmsTxtMapsTheSite(t *testing.T) {
	client := tests.New(t)
	seed(t, client)

	client.Get("/llms.txt").
		AssertOK().
		AssertSee("- [Projects](http://example.com/en/projects): searchable catalogue").
		AssertSee("## Open Source Projects\n- [filament-a](http://example.com/en/projects/filament-a): About filament-a").
		AssertSee("## Blog\n- [hello-world](http://example.com/en/blog/hello-world): About hello-world")
}

func TestStackShowsItemsWithCopyFallingBackToEnglish(t *testing.T) {
	client := tests.New(t)
	seed(t, client)

	client.Get("/pt_BR/stack").
		AssertOK().
		AssertInertia("Stack").
		AssertProp("copy.title", "Tecnologias").
		AssertProp("copy.sub", "The tools.").
		AssertProp("items.0.name", "Go").
		AssertProp("items.1.name", "Laravel for Go")
}

func TestOpenSourceShowsStatsAndTopRepos(t *testing.T) {
	client := tests.New(t)
	seed(t, client)

	client.Get("/en/open-source").
		AssertOK().
		AssertInertia("OpenSource").
		AssertProp("stats.repos", 516).
		AssertProp("stats.cards.0.label_key", "os.repos").
		AssertProp("top.0.slug", "laravel-b").
		AssertProp("sponsorsUrl", "https://github.com/sponsors/x")
}

func TestSponsorsListsTheChannels(t *testing.T) {
	client := tests.New(t)
	seed(t, client)

	client.Get("/en/sponsors").
		AssertOK().
		AssertInertia("Sponsors").
		AssertProp("publicSponsors", 2).
		AssertProp("channels.2.url", "https://patreon.com/x")
}

func TestAboutShowsTheTrajectory(t *testing.T) {
	client := tests.New(t)
	seed(t, client)

	client.Get("/en/about").
		AssertOK().
		AssertInertia("About").
		AssertProp("copy.about.intro", "Full Stack for 12 years.").
		AssertProp("metadata.2.value", "12+ years").
		AssertProp("timeline.0.year", "2024").
		AssertProp("githubUrl", "https://github.com/x")
}

func TestContactListsTheChannels(t *testing.T) {
	client := tests.New(t)
	seed(t, client)

	client.Get("/en/contact").
		AssertOK().
		AssertInertia("Contact").
		AssertProp("email", "me@example.com").
		AssertProp("social.2.url", "https://x.com/x")
}

func TestPrivacyDescribesThisPortNotTheMainSite(t *testing.T) {
	client := tests.New(t)
	seed(t, client)

	client.Get("/pt_BR/privacy").
		AssertOK().
		AssertInertia("Privacy").
		AssertProp("copy.title", "Política de privacidade").
		AssertProp("sections.1.h", "Cookies").
		AssertPropMissing("copy.sections").
		AssertProp("updated", "Última atualização: 2026-12-03")
}

func TestMcpGuidePointsAtTheMainSite(t *testing.T) {
	client := tests.New(t)
	seed(t, client)

	client.Get("/pt_BR/developers/mcp").
		AssertOK().
		AssertInertia("Mcp").
		AssertProp("copy.title", "MCP Server").
		AssertProp("endpoint", "https://main.test/mcp").
		AssertProp("body", "<h2>Ferramentas</h2>")
}
