# Nous

Content management system and blogging platform. Single binary, multiple
database backends, static site generation with live admin.

## Features

- **Dual database:** PostgreSQL and SQLite, auto-detected from DSN
- **Page types:** Generic Page, Blog Index, Gallery
- **Posts:** Separate content type with categories and tags
- **Per-page sidebar:** Each page chooses sidebar mode — None, Categories, or Blog
- **Gallery:** Dedicated gallery page type with sortable media picker, captions,
  and image grid
- **Static publishing:** Generates HTML output per page, served by the built-in
  file server
- **Admin panel:** SPA-style JSON API with vanilla JS frontend, drag-drop media
  uploads
- **Media pipeline:** Image upload, dimension extraction, automatic thumbnail
  generation; accepts all file types
- **Theme system:** File-based (no database), Core and Neon stock themes on
  embedded FS, on-disk themes override embedded
- **Taxonomies:** Hierarchical categories and free-form tags
- **Import/Export:** Full JSON export/import of site content, plus WordPress
  WXR import
- **Multi-site:** Domain-based site resolution, site switcher in admin panel,
  admin CRUD for sites
- **Navigation:** Customisable navbars and navbar items per site
- **Hotlink protection:** Configurable per-site, restricts media embedding to
  allowed domains
- **Security:** Rate limiting (token bucket), IP blocking (DB-backed with
  expiry), API key authentication, CSRF protection, bcrypt passwords
- **Session management:** Cookie-based sessions with sliding expiry and IP
  validation
- **Notifications:** Persistent error toasts with manual dismiss, auto-hiding
  success toasts
- **Migration:** Single initial DDL in per-dialect `.sql` files

## Quick Start

```sh
# Create an admin user (exits after creation)
nous --create-user admin@example.com:mypassword:admin --db /path/to/data.db

# Start the server (migrations run automatically)
nous --db /path/to/data.db

# Open http://127.0.0.1:62208/_admin/ and log in
```

For a running container, use `docker exec` or `podman exec`:

```sh
docker exec <container> nous --create-user email:password:admin
podman exec <container> nous --create-user email:password:admin
```

If the database uses a non-default DSN, pass the same `--db` the container was started with.

In Kubernetes:

```sh
kubectl exec <pod> -- nous --create-user email:password:admin
```

Or as a one-shot Job (needs the same DSN env vars as the deployment):

```sh
kubectl create job --image=<image> nous-bootstrap -- nous --create-user email:password:admin
```

## Configuration

All settings can be passed as CLI flags, environment variables, or both.

| Flag | Env Variable | Default | Description |
|------|-------------|---------|-------------|
| `--db` | `NOUS_DSN` | `~/.nous/nous.db` | Database DSN |
| `--port` | `NOUS_PORT` | `62208` | Listen port |
| `--host` | `NOUS_HOST` | `127.0.0.1` | Listen address |
| `--data` | `NOUS_DATA` | `~/.nous` | Data directory |
| `--admin-path` | `NOUS_ADMIN_PATH` | `/_admin/` | Admin panel path |
| `--session-ttl` | `NOUS_SESSION_TTL` | `1440` | Session TTL in minutes |
| `--site-name` | `NOUS_SITE_NAME` | `My Site` | Default site name |
| `--secure-cookies` | `NOUS_SECURE_COOKIES` | `false` | Set Secure flag on session and CSRF cookies |
| `--single-site` | `NOUS_SINGLE_SITE` | `false` | Disable multisite features |

Database DSNs starting with `postgres://` or `postgresql://` use PostgreSQL.
Anything else (including empty) uses SQLite.

### Example with PostgreSQL

```sh
export NOUS_DSN="postgres://user:password@localhost:5432/nous?sslmode=disable"
nous
```

### Global Flags

- `--dev` — Development mode (live template reloading, verbose logging)
- `--verbose`, `-v` — Verbose output
- `--version` — Print version and exit
- `--create-user`, `-C` — Create user (`email:password:role`) and exit

## Import / Export

Import and export are available through the admin panel. The admin API
supports full JSON site export/import (pages, categories, tags, settings,
navbars, sidebars) and WordPress WXR import (pages, posts, categories, tags).

## Database Migrations

Migrations run automatically at startup. They live in
`internal/database/migrations/` as per-dialect `.sql` files
(`001_postgres.sql`, `001_sqlite.sql`). The single initial migration creates
all tables: `users`, `sessions`, `sites`, `site_settings`, `pages`,
`page_versions`, `categories`, `tags`, `page_categories`, `page_tags`,
`media`, `media_versions`, `navbars`, `navbar_items`, `ip_blocks`,
`api_keys`, `page_media`.

The `schema_migrations` table tracks which versions have been applied.

## Architecture

```
nous
  ├── Config (flags + env vars)
  ├── Database (PostgreSQL or SQLite)
  ├── Session store (database-backed cookie sessions)
  ├── Template engine (embedded + filesystem fallback)
  ├── Publisher (static HTML generation, per-page sidebar composition)
  ├── Media processor (thumbnail generation, all file types)
  ├── Exchange (export/import)
  └── HTTP server
       ├── Admin API (/_admin/)
       ├── Public files (/)
       │   ├── Static files (from published output)
       │   ├── /_search (HTMX)
       │   ├── /_posts (HTMX)
       │   └── /_media/ (file serving)
       └── Middleware
            ├── Recovery
            ├── Logging
            ├── CORS
            ├── Security headers
            ├── Rate limiter
            ├── IP blocker
            ├── Session validation
            └── CSRF protection
```

### Data Layout

```
{data}/
  nous.db                  (SQLite database)
  themes/                  (on-disk theme overrides)
    neon/
      theme.json
      ...
  sites/
    {id}/
      public/              (published static files, served at /)
        index.html
        {slug}/index.html
      media/               (uploaded files, served at /_media/)
        {id}-{filename}
        thumb/{id}-{filename}
```

## Building

### Method 1: `go build`

```sh
go build -ldflags="-s -w \
  -X main.version=$(git describe --tags --always 2>/dev/null || echo dev) \
  -X main.commit=$(git rev-parse --short HEAD 2>/dev/null || echo '') \
  -X main.date=$(date -u +%Y-%m-%dT%H:%M:%SZ 2>/dev/null || echo '') \
  -X main.dirty=$(git diff-index --quiet HEAD 2>/dev/null || echo '1')"
```

### Method 2: `creo` (via fiat build file)

The project includes a `fiat` build file understood by
[creo](https://github.com/grimdork/creo):

| Command | Description |
|---------|-------------|
| `creo` | Production build (stripped, version injected) |
| `creo -F` | Force overwrite existing binary |
| `creo -c` | Clean build artifacts |
| `creo debug` | Debug build (no stripping) |
| `creo linux` | Cross-compile for linux/amd64 |
| `creo image` | Build OCI container image |
| `creo vet` | Run `go vet ./...` |
| `creo test` | Run vet then all tests |

## Development

```sh
nous --dev
```

Development mode enables:

- Live template reloading from disk (no restart needed)
- Verbose logging output

Template overrides can be placed in `{data}/templates/` and will take
precedence over the embedded defaults.

## Theme System

Themes live entirely on the filesystem — no database involved. Stock themes
(Core, Neon) are embedded in the binary at build time. On-disk themes under
`{data}/themes/` take precedence; the admin "fork" button copies a stock
theme there for editing. A theme is stock if its name matches an embedded
directory; otherwise it is user-created.

## API

Full API documentation including all endpoints, authentication, CSRF
protection, and rate limiting is in [API.md](API.md).

## License

MIT
