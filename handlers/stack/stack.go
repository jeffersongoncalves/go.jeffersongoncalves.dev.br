// Package stack serves /stack: the tools that build and run this Go port.
package stack

import (
	"runtime"
	"runtime/debug"
	"strings"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
)

// Item is one tool; Description is keyed by short locale, like the catalogue's titles.
type Item struct {
	Group       string            `json:"group"`
	Name        string            `json:"name"`
	Version     string            `json:"version"`
	URL         string            `json:"url"`
	Description map[string]string `json:"description"`
}

// Items lists this site's own stack, not the main site's. Go and Laravel for Go
// versions come from the build; the frontend ones mirror package.json majors.
func Items() []Item {
	return []Item{
		{"platform", "Go", strings.TrimPrefix(runtime.Version(), "go"), "https://go.dev", map[string]string{
			"en": "The language: the whole site compiles to one static binary.",
			"pt": "A linguagem: o site inteiro compila para um único binário estático.",
			"es": "El lenguaje: todo el sitio compila a un único binario estático.",
			"fr": "Le langage : tout le site se compile en un seul binaire statique.",
			"de": "Die Sprache: die ganze Website kompiliert zu einer statischen Binärdatei.",
		}},
		{"platform", "Laravel for Go", module("go.laravel.com"), "https://laravel.com/go", map[string]string{
			"en": "Routing, models, migrations, cache, queues and Inertia, the Laravel way in Go.",
			"pt": "Rotas, models, migrações, cache, filas e Inertia, do jeito Laravel em Go.",
			"es": "Rutas, modelos, migraciones, caché, colas e Inertia, al estilo Laravel en Go.",
			"fr": "Routes, modèles, migrations, cache, files et Inertia, à la manière de Laravel en Go.",
			"de": "Routing, Models, Migrationen, Cache, Queues und Inertia, im Laravel-Stil in Go.",
		}},
		{"frontend", "Inertia", "3", "https://inertiajs.com", map[string]string{
			"en": "Server-driven pages without a separate API.",
			"pt": "Páginas guiadas pelo servidor, sem API separada.",
			"es": "Páginas guiadas por el servidor, sin API aparte.",
			"fr": "Des pages pilotées par le serveur, sans API séparée.",
			"de": "Serverseitig gesteuerte Seiten ohne eigene API.",
		}},
		{"frontend", "Vue", "3", "https://vuejs.org", map[string]string{
			"en": "The page components, written in TypeScript.",
			"pt": "Os componentes das páginas, escritos em TypeScript.",
			"es": "Los componentes de las páginas, escritos en TypeScript.",
			"fr": "Les composants des pages, écrits en TypeScript.",
			"de": "Die Seitenkomponenten, in TypeScript geschrieben.",
		}},
		{"frontend", "Tailwind CSS", "4", "https://tailwindcss.com", map[string]string{
			"en": "The same theme as the main site.",
			"pt": "O mesmo tema do site principal.",
			"es": "El mismo tema que el sitio principal.",
			"fr": "Le même thème que le site principal.",
			"de": "Dasselbe Theme wie die Hauptseite.",
		}},
		{"frontend", "Vite", "8", "https://vite.dev", map[string]string{
			"en": "Builds the assets the binary serves from public/.",
			"pt": "Gera os assets que o binário serve de public/.",
			"es": "Genera los assets que el binario sirve desde public/.",
			"fr": "Construit les assets que le binaire sert depuis public/.",
			"de": "Baut die Assets, die das Binary aus public/ ausliefert.",
		}},
		{"data", "PostgreSQL", "", "https://www.postgresql.org", map[string]string{
			"en": "A mirror of the main site's catalogue, synced through its export API.",
			"pt": "Um espelho do catálogo do site principal, sincronizado pela API de export.",
			"es": "Un espejo del catálogo del sitio principal, sincronizado por su API de export.",
			"fr": "Un miroir du catalogue du site principal, synchronisé via son API d'export.",
			"de": "Ein Spiegel des Katalogs der Hauptseite, über deren Export-API synchronisiert.",
		}},
		{"data", "Redis", "", "https://redis.io", map[string]string{
			"en": "Cache and queue: a worker runs the hourly catalogue sync.",
			"pt": "Cache e fila: um worker roda a sincronização do catálogo a cada hora.",
			"es": "Caché y cola: un worker ejecuta la sincronización del catálogo cada hora.",
			"fr": "Cache et file : un worker lance la synchronisation du catalogue chaque heure.",
			"de": "Cache und Queue: ein Worker synchronisiert den Katalog stündlich.",
		}},
		{"infra", "Docker", "", "https://www.docker.com", map[string]string{
			"en": "One Alpine image for both the web server and the queue worker.",
			"pt": "Uma imagem Alpine para o servidor web e para o worker da fila.",
			"es": "Una imagen Alpine para el servidor web y el worker de la cola.",
			"fr": "Une image Alpine pour le serveur web et le worker de la file.",
			"de": "Ein Alpine-Image für Webserver und Queue-Worker.",
		}},
		{"infra", "GitHub Actions", "", "https://github.com/features/actions", map[string]string{
			"en": "Runs the tests and publishes the image to GHCR on every push.",
			"pt": "Roda os testes e publica a imagem no GHCR a cada push.",
			"es": "Ejecuta los tests y publica la imagen en GHCR en cada push.",
			"fr": "Lance les tests et publie l'image sur GHCR à chaque push.",
			"de": "Führt die Tests aus und veröffentlicht das Image bei jedem Push in GHCR.",
		}},
		{"infra", "Kronn", "", "https://kronn.io", map[string]string{
			"en": "Hosts the containers, Postgres and Redis.",
			"pt": "Hospeda os containers, o Postgres e o Redis.",
			"es": "Aloja los contenedores, Postgres y Redis.",
			"fr": "Héberge les conteneurs, Postgres et Redis.",
			"de": "Hostet die Container, Postgres und Redis.",
		}},
		{"quality", "go test", "", "https://go.laravel.com", map[string]string{
			"en": "HTTP feature tests with faked export responses.",
			"pt": "Testes de feature HTTP com respostas de export simuladas.",
			"es": "Tests de feature HTTP con respuestas de export simuladas.",
			"fr": "Tests fonctionnels HTTP avec des réponses d'export simulées.",
			"de": "HTTP-Feature-Tests mit gefälschten Export-Antworten.",
		}},
		{"quality", "vue-tsc", "", "https://github.com/vuejs/language-tools", map[string]string{
			"en": "Type-checks every page before the build.",
			"pt": "Verifica os tipos de todas as páginas antes do build.",
			"es": "Verifica los tipos de todas las páginas antes del build.",
			"fr": "Vérifie les types de chaque page avant le build.",
			"de": "Prüft die Typen jeder Seite vor dem Build.",
		}},
	}
}

func module(path string) string {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range info.Deps {
			if dep.Path == path {
				return strings.TrimPrefix(dep.Version, "v")
			}
		}
	}

	return ""
}

func Index(r *web.Request) *web.Response {
	site, err := actions.Site(r)
	if err != nil {
		return web.Fail(err)
	}

	text := site.CopyFor(r.PathValue("locale"), "stack", "seo")
	head.Merge(r, head.Head{Title: actions.Text(text["stack"], "title"), Description: actions.Text(text["stack"], "sub")})

	return inertia.Render("Stack", inertia.Props{
		"copy":  text["stack"],
		"items": Items(),
	})
}
