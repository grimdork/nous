# Architecture

## 1. Overview

Nous is a single-binary CMS that combines a live admin API with a static site
publisher. Content is managed through a web UI, and the publisher generates
flat HTML files for public consumption. It supports both SQLite (dev/small
sites) and PostgreSQL (production) with the same codebase.

## 2. Package Map

```
main.go
  └── cmd/
        ├── internal/config    — Runtime config from flags + env vars
        ├── internal/database  — Data access layer (SQLite / PostgreSQL)
        ├── internal/handlers  — HTTP routing, middleware, API handlers
        ├── internal/publisher — Static site generator (reads DB → writes HTML)
        ├── internal/session   — Server-side session store (DB-backed)
        └── internal/template  — Go html/template loader + cache + composer
internal/exchange  — Import/export (native JSON + WordPress WXR)
internal/media     — Image processing (decode, thumbnail)
internal/models    — Pure data types (no internal imports)
                     (see Section 3 for ER diagram)
templates          — Embedded admin UI + stock themes (go:embed)
```

Dependencies flow downward:

```
cmd ──────→ config, database, handlers, session, template, publisher
handlers ─┬→ publisher ─→ database ─→ models
          ├→ session   ─→ database ─→ models
          ├→ template
          ├→ config
          └→ database
```

`models` is the leaf package — every other internal package imports it, it
imports nothing internal.

## 3. Data Model

```
Site (1)───(N) Page
Site (1)───(N) Media
Site (1)───(N) Category
Site (1)───(N) Tag
Site (1)───(N) Navbar
Site (1)───(N) Sidebar
Site (1)───(N) Gallery
Site (1)───(N) Setting
Site (1)───(N) APIKey

Page (N)───(N) Category       (via page_categories)
Page (N)───(N) Tag             (via page_tags)
Page (1)───(N) Media           (via page_media)
Page (1)───(N) PageVersion

Media (1)───(N) MediaVersion
Media (N)───(N) Gallery        (via gallery_media)

Navbar (1)──(N) NavbarItem

User (1)────(N) Session
User (1)────(N) Site (owner)
```

Three content types on `Page`:
- **Generic Page** (`type='page'`) — standard content page
- **Blog Index** (`type='page'` with `sidebar_mode='blog'`) — blog front
- **Gallery** (`type='gallery'`) — image gallery

Posts are Pages with `type='post'` — separate from the page tree, shown
under a dedicated "Posts" nav entry.

## 4. Data Flow: Publishing

The static site publisher is the core differentiator. The full path from
edit to live site is:

```
Admin edits content
  → PATCH /<admin-path>/api/pages/{id}  (persisted to DB)
  → POST /<admin-path>/api/publish       (triggers regeneration)
    → handler.handlePublish
      → publisher.PublishSite(siteID)
        → for each published page:
            → template.Engine.Compose(snippets, layout)
              → executes composed template with page data
            → writes <dataDir>/sites/<id>/public/<slug>/index.html
        → also writes: index.html, blog fronts, category pages,
          gallery pages, theme CSS, shared content.css
```

Public traffic reads pre-generated HTML from disk — no DB queries, no
template execution. This makes the public site fast and resilient.

## 5. Request Lifecycle

### Admin requests

```
HTTP → Recovery → Logging → SecurityHeaders → CORS → EnsureCSRFToken
  → CSRFMiddleware → IPBlocker → RateLimit → mux → serveAdmin
    → authenticateRequest
      → match resource route (serveAdminAPI dispatches by path)
        → resource handler (pages, media, themes, users, etc.)
          → writeJSON response
```

### Public requests

```
HTTP → servePublic
  → resolveSiteID (domain match → fallback to first site)
    → /_search   — HTMX search endpoint
    → /_posts    — HTMX paginated post listing
    → /_media/   — file serving with hotlink protection
    → /          — static index.html or welcome page
```

The public path is deliberately simple — no middleware stack, no sessions.
Published content is pre-rendered HTML on disk.

## 6. Key Design Decisions

**Static site generation.** Public traffic hits flat files on disk. The DB
and template engine are only involved during publishing. This is what makes
the system lightweight — a single binary with no runtime DB dependency for
public traffic.

**Dual database support.** SQLite (`modernc.org/sqlite`) for dev and small
sites, PostgreSQL (`pgx`) for production. The `database.DB` methods
(`ExecQ`, `QueryQ`, `QueryRowQ`, `PrepareQ`) abstract away placeholder
style (`?` → `$N`) and type conversion (`Timestamp` → ISO 8601 for SQLite,
native `time.Time` for pgx).

**File-based themes.** Theme metadata lives in `theme.json` on disk, not in
the database. Stock themes (core, neon) are embedded at compile time via
`//go:embed`. User themes are on-disk under `<dataDir>/themes/`. Stock
determination is purely embed-FS existence — no `is_stock` column.

**Automatic migrations.** No `--migrate` flag. `RunMigrations()` runs on
every startup. Per-dialect `.sql` files live in
`internal/database/migrations/` and are loaded via `//go:embed`. SQLite
errors for `duplicate column` and `no such column` are silently forgiven to
support idempotent re-runs.

**Flag-based CLI.** `nous [flags]` starts the server. `nous --create-user
email:password:role` creates a user and exits. No subcommands. This keeps
the entry point simple — suitable for containerised deployments where you
exec into the container to create users.

**Squashed migration.** A single `v1` migration contains the entire schema.
Old databases need re-creation. This simplifies new installs and avoids a
chain of incremental migrations.

**No runtime admin UI rendering.** The admin UI is server-rendered Go
templates with vanilla JavaScript for interactivity. No client-side
framework, no npm, no build step. Static assets (CSS, JS) are embedded in
the binary.

## 7. Admin API

17 resource groups under `<adminPath>/api/`:

| Resource | Methods | Description |
|---|---|---|
| `auth` | POST, GET | Login, logout, session check |
| `pages` | GET, POST, PUT, PATCH, DELETE | Page and post CRUD |
| `categories` | GET, POST, PUT, PATCH, DELETE | Category CRUD + sort order |
| `tags` | GET, POST, PUT, DELETE | Tag CRUD |
| `media` | GET, POST, PUT, PATCH, DELETE | Media upload, replace, metadata |
| `folders` | GET, POST, PUT, DELETE | Media folder CRUD |
| `galleries` | GET, POST, PUT, DELETE | Gallery CRUD |
| `gallery-media` | GET, POST, DELETE | Gallery-media assignments |
| `settings` | GET, PUT | Site settings |
| `navbars` | GET, POST, PUT, DELETE | Navbar CRUD |
| `navbar-items` | GET, POST, PUT, DELETE | Navbar item CRUD |
| `publish` | POST | Trigger static site generation |
| `export` | GET, POST | Export/import site as JSON |
| `sites` | GET, POST, PUT, DELETE | Multi-site management |
| `themes` | GET, POST, PUT, DELETE | Theme CRUD + file editor |
| `api-keys` | GET, POST, PUT, DELETE | API key management |
| `users` | GET, POST, PUT, DELETE | User management |

Authentication: session cookie (Browser) or Bearer token (API keys). CSRF
protection for cookie-authenticated mutating requests. Rate limiting: 30
req/s default with 60 burst, per-IP token bucket.

Full details in [API.md](API.md).

## 8. Template System

The `template.Engine` is the single point for loading, caching, and
executing Go templates.

**Sources:**
1. **Disk** — if `dir` is set, file is read from `<dir>/<name>`. Exists
   primarily for dev mode and user themes.
2. **Embed** — falls back to the compiled-in `embed.FS`. Contains the admin
   UI templates and stock themes.

**Cache:** Parsed `*template.Template` objects are cached in a
`map[string]*template.Template` protected by `sync.RWMutex`. `Invalidate()`
removes a single entry from the cache.

**Composition:** `Compose(names, layout)` reads multiple template files,
concatenates them with `\n` separators, appends a `{{define "layout"}}...`
block containing the layout string, and parses the result as a single
`*template.Template`. This is used by the publisher to build full page
templates from header/body/footer snippets.

Example — composing a page from three component files:

```
tmpl, err := engine.Compose([]string{
    "header.gohtml",
    "page.gohtml",
    "footer.gohtml",
}, layout)
```

**Available template function:** `truncate(s string, n int) string` —
strips HTML tags, truncates to `n` runes, appends `...`.

Usage in templates: `{{ .Content | truncate 100 }}` renders the first 100
runes of the content with HTML stripped and `...` appended if truncated.

## 9. Middleware Stack

Applied in order (outermost first):

```
RecoveryMiddleware       — Panic recovery (returns 500)
LoggingMiddleware        — Request logging
SecurityHeadersMiddleware— X-Content-Type-Options, X-Frame-Options, etc.
CORSMiddleware           — CORS headers
EnsureCSRFToken          — Sets CSRF cookie if missing
CSRFMiddleware           — Validates X-CSRF-Token header against cookie
IPBlocker.Middleware     — Blocks known-bad IPs
RateLimitMiddleware      — Per-IP token bucket (30 req/s, burst 60)
```

**Rate-limit behaviour.** The `RateLimitMiddleware` uses a per-IP token
bucket. Each IP starts with `burst` tokens (default 60). Every `allow()`
call consumes 1 token. Tokens refill at `rate` per second (default 30),
capped by burst. When tokens reach 0 the request is rejected with 429.
Stale IP buckets are reaped after 5 minutes of inactivity.

Admin API auth is checked inside `serveAdmin()` — if no valid session or
API key is found, the request returns 401 before reaching resource handlers
(skip auth for `auth/login`).

## 10. Testing

**TestFixture pattern.** Handler tests create an in-memory SQLite database,
run migrations, create a test user and site, set up a session, and wire up
the full middleware stack. The `testFixture` struct provides helper methods:

- `request(t, method, path, body, token)` — JSON request through the full
  middleware stack
- `login(t)` — creates a session and returns the token

**Running tests.**

```
creo test              # vet + test with coverage profile
creo cover             # generate HTML report from last test run
go test ./...          # run all tests without coverage
go test -race ./...    # run all tests with race detector
```

**Coverage targets.** 80%+ per package, 100% for models and config.
Coverage is tracked in CI via `creo test` (which runs `go test
-coverprofile=coverage.out ./...`). HTML reports are generated by
`creo cover`.

**What's tested:**
- All API resource handlers (CRUD, auth, error responses)
- Publisher output (page, blog, category, gallery, theme CSS)
- Template engine (render, compose, cache, invalidation)
- Session store (create, get, delete, expiry, cleanup)
- Exchange (JSON import/export round-trip, WXR XML parsing)
- Media processing (image decode, thumbnail generation, variants)
- Database (all CRUD operations, migrations, transactions)
- Middleware (CSRF, rate-limit, IP blocking, logging, CORS)
- Integration (end-to-end page publish cycle)

**Not tested:** Admin UI JavaScript. The JS is vanilla, embedded in Go
templates, and has no test infrastructure. Testing it would require a
Node.js / Playwright setup.

## 11. Build & Configuration

### Building

```
creo          # builds to ./build/nous (stripped, with version tags)
go build      # raw build without creo
```

### Configuration

All config is flag-based with `NOUS_*` environment variable fallbacks:

| Flag | Env | Default | Description |
|---|---|---|---|
| `--host` | `NOUS_HOST` | `127.0.0.1` | Listen address |
| `--port` | `NOUS_PORT` | `62208` | Listen port |
| `--db` | `NOUS_DSN` | `nous.db` | Database DSN |
| `--data` | `NOUS_DATA` | `./data` | Data directory |
| `--admin-path` | `NOUS_ADMIN_PATH` | `/_admin/` | Admin URL prefix |
| `--session-ttl` | `NOUS_SESSION_TTL` | `1440` | Session TTL (minutes) |
| `--secure-cookies` | `NOUS_SECURE_COOKIES` | `false` | Secure cookie flag |
| `--single-site` | `NOUS_SINGLE_SITE` | `false` | Single-site mode |
| `--dev` | `NOUS_DEV` | `false` | Dev mode (on-disk templates) |
| `--create-user` | — | — | Create user and exit |

`--create-user` has no env var — it is a one-shot action that exits after
completing, not a server runtime setting.

### Deployment

Single binary + data directory. No external dependencies at runtime.
The data directory contains:
```
<dataDir>/
  nous.db                   — SQLite database (if using SQLite)
  sites/<id>/public/        — Published static files
  sites/<id>/media/         — Uploaded media
  themes/                   — User-installed themes
```
