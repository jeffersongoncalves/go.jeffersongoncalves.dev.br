# go.jeffersongoncalves.dev.br

The public side of [jeffersongoncalves.dev.br](https://jeffersongoncalves.dev.br) ported to [Laravel for Go](https://laravel.com/go), with Inertia and Vue. Sibling port: [rust.jeffersongoncalves.dev.br](https://github.com/jeffersongoncalves/rust.jeffersongoncalves.dev.br) (same frontend, Laravel for Rust backend).

> Laravel for Go is in beta, so this site may break on framework updates.

## What it serves

- `/{locale}`: home with featured projects and catalogue stats
- `/{locale}/projects`: the catalogue, with search, category, origin and sort filters and topic chips
- `/{locale}/projects/{slug}`: a project page; the README loads as a deferred prop
- `/{locale}/articles`, `/news`, `/blog` (each with `/feed`), `/links`, `/open-source`, `/sponsors`, `/about`, `/contact`: content and copy from the main site's export API
- `/{locale}/stack` and `/{locale}/privacy`: this port's own stack and privacy policy
- `/{locale}/developers/mcp`: setup for the MCP server, which runs on the main site only
- `/sitemap.xml` (hreflang alternates), `/llms.txt` and `/robots.txt` (no AI training)

Locales: `pt_BR`, `en`, `es`, `fr`, `de`. A bare `/` redirects by `Accept-Language`, and pre-i18n URLs such as `/about` or `/blog/{slug}` 301 to the same page in the preferred locale.

Every page is `noindex, follow`, with its canonical on the main site, so search engines index only jeffersongoncalves.dev.br.

## Data

The site keeps its own Postgres database, a mirror of the main site's catalogue. Redis holds the cache and the queue:

- the `sync-projects` tick, in the web process, queues a `catalogue.sync` job on boot and then hourly. A `queue:work` process runs it: it pulls `GET /api/export/projects` from the main site and deletes rows the main site stops publishing.
- READMEs come from `GET /api/export/projects/{slug}/readme`, already sanitized by the main site, and are cached for 24 hours.
- `projects:sync` runs a sync by hand.

| Env | Meaning |
| --- | --- |
| `MAIN_SITE_URL` | Main site base URL (default `https://jeffersongoncalves.dev.br`) |
| `EXPORT_API_TOKEN` | Bearer token, the same value as the main site's `EXPORT_API_TOKEN` |
| `APP_KEY` | `./app key:generate --show` |
| `APP_URL` | `https://go.jeffersongoncalves.dev.br` |
| `DATABASE_URL` | `postgres://user:secret@host:5432/db` (`DB_*` variables are ignored) |
| `REDIS_URL` | `redis://:secret@host:6379` (`REDIS_HOST`/`REDIS_PASSWORD` are ignored) |
| `REDIS_DB`, `REDIS_CACHE_DB` | Queue and cache databases (default `0` and `1`) |

## Development

```shell
pnpm install && pnpm run build
cp .env.example .env && go run . key:generate && go run . migrate
go run .            # http://127.0.0.1:8000
go test ./...
```

## Docker

```shell
docker build -t go-site .
docker run -p 8000:8000 --env-file .env go-site   # migrates, starts a queue worker, serves on :8000
```

With no command the container migrates, runs `queue:work` in the background (restarted if it exits) and serves. Any other command runs as an app command instead (`queue:work`, `projects:sync`...), such as a dedicated worker container.

## License

MIT
