// Package feeds serves each editorial section's RSS feed (/{section}/feed).
package feeds

import (
	"encoding/xml"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/editorial"
	"app/models"
)

type rss struct {
	XMLName xml.Name `xml:"rss"`
	Version string   `xml:"version,attr"`
	Atom    string   `xml:"xmlns:atom,attr"`
	Channel channel  `xml:"channel"`
}

type channel struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	Language    string `xml:"language"`
	Self        struct {
		Href string `xml:"href,attr"`
		Rel  string `xml:"rel,attr"`
		Type string `xml:"type,attr"`
	} `xml:"atom:link"`
	Items []item `xml:"item"`
}

type item struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        guid   `xml:"guid"`
	PubDate     string `xml:"pubDate,omitempty"`
	Description string `xml:"description"`
}

type guid struct {
	Permalink string `xml:"isPermaLink,attr"`
	URL       string `xml:",chardata"`
}

// ponytail: built per request from the mirror; cache it if the feed gets hot.
func Show(r *web.Request) *web.Response {
	locale := r.PathValue("locale")
	section := editorial.Section(r)
	base := "/" + locale + "/" + section

	posts, err := model.Query[models.Project]().
		WhereEq("category", models.EditorialSections[section]).
		OrderByRaw("published_at is null").
		OrderByDesc("published_at").
		OrderByDesc("id").
		Limit(50).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	title, lede := actions.Heading(r, locale, section)
	feed := rss{Version: "2.0", Atom: "http://www.w3.org/2005/Atom", Channel: channel{
		Title:       title + " — Jefferson Gonçalves",
		Link:        urls.To(r, base),
		Description: lede,
		Language:    strings.ReplaceAll(locale, "_", "-"),
	}}
	feed.Channel.Self.Href = urls.To(r, base+"/feed")
	feed.Channel.Self.Rel = "self"
	feed.Channel.Self.Type = "application/rss+xml"

	for _, post := range posts {
		link := urls.To(r, base+"/"+post.Slug)
		entry := item{Title: post.Name, Link: link, GUID: guid{"true", link}, Description: post.Name}
		if text := models.Translated(post.Title.V, locale); text != "" {
			entry.Description = text
		}
		if post.PublishedAt != nil {
			entry.PubDate = post.PublishedAt.UTC().Format(time.RFC1123Z)
		}
		feed.Channel.Items = append(feed.Channel.Items, entry)
	}

	body, err := xml.Marshal(feed)
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(xml.Header+string(body)).
		WithStatus(http.StatusOK).
		WithHeader("Content-Type", "application/rss+xml; charset=utf-8")
}
