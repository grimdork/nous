# API

The admin API lives under `/{admin-prefix}/api/`. All responses are JSON.
Mutating requests require a valid CSRF token. Most resources require admin
role.

## Authentication

Two methods are supported:

**Session cookie** — POST to `auth/login` with `{"email": "...", "password": "..."}`
to receive a session cookie. Subsequent requests are authenticated via the
cookie. Use `auth/logout` to end the session.

**Bearer token** — set the `Authorization: Bearer <key>` header. API keys are
created in the admin panel under Settings → API Keys. The full key is shown
exactly once at creation. Keys are stored as SHA256 hashes with an 8-character
prefix for lookup.

### Auth endpoints

| Method | Path | Description |
|--------|------|-------------|
| POST | `auth/login` | Log in with email/password |
| POST | `auth/logout` | End the session |
| GET | `auth/me` | Return current user info |

## CSRF Protection

All mutating requests (POST, PUT, PATCH, DELETE) must include the
`X-CSRF-Token` header. The token is read from the `csrf_token` cookie set
by the server on page load. GET, HEAD, and OPTIONS requests are exempt.

## Rate Limiting

Requests are rate-limited per IP using a token bucket algorithm. Burst is
allowed up to a configurable limit, after which requests are throttled.

## Public Comments

Comment endpoints are public and are not under the admin prefix. A page or
post must have comments enabled before its published widget is rendered. The
widget is collapsed initially and fetches its thread only when expanded.

### `comments`

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/comments?path=/example` | Fetch threaded comments for a published page path |
| POST | `/api/comments` | Create a root comment or reply |

The POST body is JSON:

```json
{
  "path": "/example",
  "name": "Visitor",
  "email": "visitor@example.com",
  "content": "A comment",
  "parent_id": ""
}
```

`parent_id` is optional. An empty value creates a root comment; otherwise it
creates a reply to the referenced comment. For the current anonymous posting
flow, Nous stores the public name and reference email with the request IP and
passes the resulting identity to `karu`. Email addresses are not returned as
public author information.

## Resources

All endpoints require admin role unless noted otherwise. Resources that
operate on a specific site accept a `?site_id=N` query parameter
(defaults to the first site).

### `pages`

| Method | Path | Description |
|--------|------|-------------|
| GET | `pages` | List pages (query: `type`, `status`, `offset`, `limit`) |
| GET | `pages/{id}` | Get page with categories, tags, and media |
| POST | `pages` | Create a page |
| PUT | `pages/{id}` | Update a page |
| PATCH | `pages/{id}` | Patch page status |
| DELETE | `pages/{id}` | Delete a page |

### `categories`

| Method | Path | Description |
|--------|------|-------------|
| GET | `categories` | List categories |
| GET | `categories/{id}` | Get a category |
| POST | `categories` | Create a category |
| PUT | `categories/{id}` | Update a category |
| PATCH | `categories/{id}` | Reorder a category |
| DELETE | `categories/{id}` | Delete a category |

### `tags`

| Method | Path | Description |
|--------|------|-------------|
| GET | `tags` | List tags |
| GET | `tags/{id}` | Get a tag |
| POST | `tags` | Create a tag |
| PUT | `tags/{id}` | Update a tag |
| DELETE | `tags/{id}` | Delete a tag |

### `media`

| Method | Path | Description |
|--------|------|-------------|
| GET | `media` | List media (query: `folder_id`) |
| GET | `media/{id}` | Get a media item |
| POST | `media` | Upload files (multipart/form-data, field name `file`) |
| POST | `media/regenerate` | Regenerate thumbnails (admin) |
| PUT | `media/{id}` | Replace media file |
| PATCH | `media/{id}` | Update media metadata |
| DELETE | `media/{id}` | Delete a media item |

### `folders`

| Method | Path | Description |
|--------|------|-------------|
| GET | `folders` | List media folders |
| POST | `folders` | Create a media folder |
| PUT | `folders/{id}` | Rename a media folder |
| DELETE | `folders/{id}` | Delete a media folder |

### `galleries`

| Method | Path | Description |
|--------|------|-------------|
| GET | `galleries` | List galleries |
| GET | `galleries/{id}` | Get a gallery with categories |
| POST | `galleries` | Create a gallery |
| PUT | `galleries/{id}` | Update a gallery |
| DELETE | `galleries/{id}` | Delete a gallery |

### `gallery-media`

| Method | Path | Description |
|--------|------|-------------|
| GET | `gallery-media/{id}` | List media in a gallery |
| POST | `gallery-media/{id}` | Add media to a gallery |
| DELETE | `gallery-media/{id}/{media_id}` | Remove media from a gallery |

### `navbars`

| Method | Path | Description |
|--------|------|-------------|
| GET | `navbars` | List navbars |
| GET | `navbars/{id}` | Get a navbar with items |
| POST | `navbars` | Create a navbar |
| PUT | `navbars/{id}` | Update a navbar |
| DELETE | `navbars/{id}` | Delete a navbar |

### `navbar-items`

| Method | Path | Description |
|--------|------|-------------|
| GET | `navbar-items/{navbar_id}` | List items for a navbar |
| POST | `navbar-items` | Create a navbar item |
| PUT | `navbar-items/{id}` | Update a navbar item |
| DELETE | `navbar-items/{id}` | Delete a navbar item |

### `themes`

| Method | Path | Description |
|--------|------|-------------|
| GET | `themes` | List themes |
| POST | `themes` | Fork a stock theme (body: `{"name": "..."}`) |
| PUT | `themes/{name}` | Update theme page types |
| DELETE | `themes/{name}` | Delete a user theme |

Theme file editing is at `themes/files?name={name}&path={path}` (GET to read, PUT to write).
Theme import/export is at `themes/transfer` (POST to upload a zip archive).

### `api-keys`

| Method | Path | Description |
|--------|------|-------------|
| GET | `api-keys` | List API keys |
| POST | `api-keys` | Create a key (body: `{"name": "..."}`, returns `secret` once) |
| PUT | `api-keys/{id}` | Toggle enabled (body: `{"enabled": true/false}`) |
| DELETE | `api-keys/{id}` | Delete an API key |

### `settings`

| Method | Path | Description |
|--------|------|-------------|
| GET | `settings` | Get all site settings |
| POST | `settings` | Save site settings |

### `sites`

Requires `--single-site=false`. Admin role required.

| Method | Path | Description |
|--------|------|-------------|
| GET | `sites` | List sites |
| GET | `sites/{id}` | Get a site |
| POST | `sites` | Create a site |
| PUT | `sites/{id}` | Update a site |
| DELETE | `sites/{id}` | Delete a site |

### `users`

| Method | Path | Description |
|--------|------|-------------|
| GET | `users` | List users |
| GET | `users/{id}` | Get a user |
| POST | `users` | Create a user |
| PUT | `users/{id}` | Update a user |
| DELETE | `users/{id}` | Delete a user |

### `publish`

| Method | Path | Description |
|--------|------|-------------|
| POST | `publish` | Regenerate static HTML for the site |

### `export` / `import`

| Method | Path | Description |
|--------|------|-------------|
| POST | `export` | Export site as JSON |
| POST | `import` | Import a JSON or WordPress WXR file (multipart/form-data) |

## Response Format

Successful responses return JSON with the requested data under a resource key
(e.g. `{"pages": [...]}`, `{"page": {...}}`). Mutations return
`{"status": "ok"}` on success.

Errors return `{"error": "message"}` with an appropriate HTTP status code.
