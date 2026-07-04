DELETE FROM schema_migrations;

CREATE TABLE IF NOT EXISTS users (
id INTEGER PRIMARY KEY AUTOINCREMENT,
email TEXT UNIQUE NOT NULL,
password_hash TEXT NOT NULL,
display_name TEXT NOT NULL DEFAULT '',
role TEXT NOT NULL DEFAULT 'user',
created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE IF NOT EXISTS sessions (
token TEXT PRIMARY KEY,
user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
expires_at TEXT NOT NULL,
ip TEXT NOT NULL DEFAULT '',
created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE IF NOT EXISTS sites (
id INTEGER PRIMARY KEY AUTOINCREMENT,
name TEXT NOT NULL DEFAULT '',
domain TEXT UNIQUE NOT NULL DEFAULT '',
owner_id INTEGER REFERENCES users(id),
theme TEXT NOT NULL DEFAULT 'core',
created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE IF NOT EXISTS site_users (
site_id INTEGER NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
role TEXT NOT NULL DEFAULT 'user',
PRIMARY KEY (site_id, user_id)
);

CREATE TABLE IF NOT EXISTS site_settings (
site_id INTEGER NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
key TEXT NOT NULL,
value TEXT NOT NULL DEFAULT '',
PRIMARY KEY (site_id, key)
);

CREATE TABLE IF NOT EXISTS pages (
id INTEGER PRIMARY KEY AUTOINCREMENT,
site_id INTEGER NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
type TEXT NOT NULL DEFAULT 'page',
title TEXT NOT NULL DEFAULT '',
slug TEXT NOT NULL DEFAULT '',
content TEXT NOT NULL DEFAULT '',

featured_media_id INTEGER,
author_id INTEGER NOT NULL REFERENCES users(id),
status TEXT NOT NULL DEFAULT 'draft',
template TEXT NOT NULL DEFAULT '',
published_at TEXT,
created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
is_home INTEGER NOT NULL DEFAULT 0,
path TEXT NOT NULL DEFAULT '',
show_navbar INTEGER NOT NULL DEFAULT 1,
gallery_id INTEGER REFERENCES galleries(id),
gallery_type TEXT NOT NULL DEFAULT 'grid',
sidebar_pos TEXT NOT NULL DEFAULT 'right',
blog_style TEXT NOT NULL DEFAULT 'index',
sidebar_mode TEXT NOT NULL DEFAULT 'categories',
posts_per_page INTEGER NOT NULL DEFAULT 5,
UNIQUE(site_id, slug)
);

CREATE TABLE IF NOT EXISTS page_versions (
id INTEGER PRIMARY KEY AUTOINCREMENT,
page_id INTEGER NOT NULL REFERENCES pages(id) ON DELETE CASCADE,
version INTEGER NOT NULL,
title TEXT NOT NULL DEFAULT '',
content TEXT NOT NULL DEFAULT '',

saved_by INTEGER REFERENCES users(id),
created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
UNIQUE(page_id, version)
);

CREATE TABLE IF NOT EXISTS categories (
id INTEGER PRIMARY KEY AUTOINCREMENT,
site_id INTEGER NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
name TEXT NOT NULL DEFAULT '',
slug TEXT NOT NULL DEFAULT '',
description TEXT NOT NULL DEFAULT '',
parent_id INTEGER REFERENCES categories(id),
sort_order INTEGER NOT NULL DEFAULT 0,
UNIQUE(site_id, slug)
);

CREATE TABLE IF NOT EXISTS tags (
id INTEGER PRIMARY KEY AUTOINCREMENT,
site_id INTEGER NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
name TEXT NOT NULL DEFAULT '',
slug TEXT NOT NULL DEFAULT '',
UNIQUE(site_id, slug)
);

CREATE TABLE IF NOT EXISTS page_categories (
page_id INTEGER NOT NULL REFERENCES pages(id) ON DELETE CASCADE,
category_id INTEGER NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
PRIMARY KEY (page_id, category_id)
);

CREATE TABLE IF NOT EXISTS page_tags (
page_id INTEGER NOT NULL REFERENCES pages(id) ON DELETE CASCADE,
tag_id INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
PRIMARY KEY (page_id, tag_id)
);

CREATE TABLE IF NOT EXISTS media (
id INTEGER PRIMARY KEY AUTOINCREMENT,
site_id INTEGER NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
filename TEXT NOT NULL DEFAULT '',
original_name TEXT NOT NULL DEFAULT '',
path TEXT NOT NULL DEFAULT '',
mime_type TEXT NOT NULL DEFAULT '',
size_bytes INTEGER NOT NULL DEFAULT 0,
width INTEGER NOT NULL DEFAULT 0,
height INTEGER NOT NULL DEFAULT 0,
thumbnail_path TEXT NOT NULL DEFAULT '',
alt_text TEXT NOT NULL DEFAULT '',
description TEXT NOT NULL DEFAULT '',
uploaded_by INTEGER REFERENCES users(id),
folder_id INTEGER REFERENCES media_folders(id),
created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE IF NOT EXISTS media_versions (
id INTEGER PRIMARY KEY AUTOINCREMENT,
media_id INTEGER NOT NULL REFERENCES media(id) ON DELETE CASCADE,
version INTEGER NOT NULL,
filename TEXT NOT NULL DEFAULT '',
path TEXT NOT NULL DEFAULT '',
size_bytes INTEGER NOT NULL DEFAULT 0,
uploaded_by INTEGER REFERENCES users(id),
created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
UNIQUE(media_id, version)
);

CREATE TABLE IF NOT EXISTS media_folders (
id INTEGER PRIMARY KEY AUTOINCREMENT,
site_id INTEGER NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
name TEXT NOT NULL DEFAULT '',
parent_id INTEGER REFERENCES media_folders(id) ON DELETE CASCADE,
created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE IF NOT EXISTS navbars (
id INTEGER PRIMARY KEY AUTOINCREMENT,
site_id INTEGER NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
name TEXT NOT NULL DEFAULT '',
page_type_filter TEXT NOT NULL DEFAULT '',
created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
UNIQUE(site_id, name)
);

CREATE TABLE IF NOT EXISTS navbar_items (
id INTEGER PRIMARY KEY AUTOINCREMENT,
navbar_id INTEGER NOT NULL REFERENCES navbars(id) ON DELETE CASCADE,
parent_id INTEGER REFERENCES navbar_items(id),
label TEXT NOT NULL DEFAULT '',
url TEXT NOT NULL DEFAULT '',
page_id INTEGER REFERENCES pages(id),
sort_order INTEGER NOT NULL DEFAULT 0,
target TEXT NOT NULL DEFAULT '_self',
created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE IF NOT EXISTS sidebars (
id INTEGER PRIMARY KEY AUTOINCREMENT,
site_id INTEGER NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
name TEXT NOT NULL DEFAULT '',
content TEXT NOT NULL DEFAULT '',
type TEXT NOT NULL DEFAULT 'recent-posts',
sort_order INTEGER NOT NULL DEFAULT 0,
created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE IF NOT EXISTS page_media (
page_id INTEGER NOT NULL REFERENCES pages(id) ON DELETE CASCADE,
media_id INTEGER NOT NULL REFERENCES media(id) ON DELETE CASCADE,
sort_order INTEGER NOT NULL DEFAULT 0,
caption TEXT NOT NULL DEFAULT '',
PRIMARY KEY (page_id, media_id)
);

CREATE TABLE IF NOT EXISTS ip_blocks (
ip TEXT PRIMARY KEY,
reason TEXT NOT NULL DEFAULT '',
blocked_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
expires_at TEXT
);

CREATE TABLE IF NOT EXISTS api_keys (
id INTEGER PRIMARY KEY AUTOINCREMENT,
user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
site_id INTEGER NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
key_prefix TEXT NOT NULL,
secret_hash TEXT NOT NULL,
name TEXT NOT NULL DEFAULT '',
enabled INTEGER NOT NULL DEFAULT 1,
last_used TEXT,
created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
UNIQUE(key_prefix)
);

CREATE TABLE IF NOT EXISTS galleries (
id INTEGER PRIMARY KEY AUTOINCREMENT,
site_id INTEGER NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
title TEXT NOT NULL DEFAULT '',
slug TEXT NOT NULL DEFAULT '',
description TEXT NOT NULL DEFAULT '',
thumbnail_id INTEGER,
created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE IF NOT EXISTS gallery_categories (
id INTEGER PRIMARY KEY AUTOINCREMENT,
gallery_id INTEGER NOT NULL REFERENCES galleries(id) ON DELETE CASCADE,
parent_id INTEGER REFERENCES gallery_categories(id) ON DELETE SET NULL,
name TEXT NOT NULL DEFAULT '',
slug TEXT NOT NULL DEFAULT '',
sort_order INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS gallery_media (
id INTEGER PRIMARY KEY AUTOINCREMENT,
gallery_id INTEGER NOT NULL REFERENCES galleries(id) ON DELETE CASCADE,
category_id INTEGER REFERENCES gallery_categories(id) ON DELETE SET NULL,
media_id INTEGER NOT NULL REFERENCES media(id) ON DELETE CASCADE,
sort_order INTEGER NOT NULL DEFAULT 0,
caption TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions(expires_at);
CREATE INDEX IF NOT EXISTS idx_pages_site_id ON pages(site_id);
CREATE INDEX IF NOT EXISTS idx_pages_status ON pages(status);
CREATE INDEX IF NOT EXISTS idx_pages_type ON pages(type);
CREATE INDEX IF NOT EXISTS idx_pages_published_at ON pages(published_at);
CREATE INDEX IF NOT EXISTS idx_pages_is_home ON pages(is_home);
CREATE INDEX IF NOT EXISTS idx_media_site_id ON media(site_id);
CREATE INDEX IF NOT EXISTS idx_media_folders_site_id ON media_folders(site_id);
CREATE INDEX IF NOT EXISTS idx_media_folders_parent_id ON media_folders(parent_id);
CREATE INDEX IF NOT EXISTS idx_media_folder_id ON media(folder_id);
CREATE INDEX IF NOT EXISTS idx_page_media_page_id ON page_media(page_id);
CREATE INDEX IF NOT EXISTS idx_api_keys_site_id ON api_keys(site_id);
CREATE INDEX IF NOT EXISTS idx_galleries_site_id ON galleries(site_id);
CREATE INDEX IF NOT EXISTS idx_gallery_categories_gallery_id ON gallery_categories(gallery_id);
CREATE INDEX IF NOT EXISTS idx_gallery_media_gallery_id ON gallery_media(gallery_id);
CREATE INDEX IF NOT EXISTS idx_gallery_media_category_id ON gallery_media(category_id);