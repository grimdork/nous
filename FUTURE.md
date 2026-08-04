# Future Ideas

Unimplemented roadmap, grouped by area. Partially covered items are marked.

## Content & Publishing

- **RSS/Atom feeds** — auto-generated per site and per blog
- **Sitemap.xml and robots.txt** — auto-generated per site during publish
- **Content scheduling** — queue posts for future publication and automatic unpublish
- **Revisions / draft history** — versioned content snapshots with restore
- **Multi-language content** — i18n for pages and posts, per-locale slugs
- **Draft → review → approve workflow** — editorial handoff between roles
- **Per-page SEO fields** — meta title/description, OpenGraph and Twitter cards, canonical URLs (`pages.meta` already exists and is unused)

## Search & Discovery

- **Full-text search** — replace the in-memory substring scan of the newest 50 pages with Postgres FTS / SQLite FTS5
- **Media library search** — filter by name, type, folder, upload date

## Distribution & Social

- **ActivityPub / Fediverse** — federate posts to Mastodon etc.
- **Webmention** — receive and send pingbacks
- **Newsletter / email subscriptions** — subscribe readers, notify on new posts
- **Webhook callbacks** — notify external services on publish/unpublish (partial: post-publish triggers cover plugin hooks; this is for configured HTTP endpoints)

## Administration

- **Dark mode admin theme**
- **Headless content API** — public JSON endpoints with filtering and sorting for SPA/API clients
- **Granular capabilities** — move beyond the fixed four roles to per-action permissions
- **Content notifications** — not just error toasts: publish/comment/import notifications

## Site & Media

- **Media CDN** — S3-compatible storage with on-the-fly image optimisation
- **Responsive images** — WebP/AVIF variants and `srcset` generation at publish time
- **Comment improvements** — real threaded visitor UI, comment moderation, per-content spam throttle (currently a collapsed JSON dump)
- **Better media metadata** — EXIF/IPTC extraction, focal point cropping

## Authentication

- **OAuth2 / OpenID Connect** — login via GitHub, Google, etc.
