-- Add comments_enabled to pages and galleries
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

ALTER TABLE pages ADD COLUMN comments_enabled BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE galleries ADD COLUMN comments_enabled BOOLEAN NOT NULL DEFAULT FALSE;

-- Create comment_users table
CREATE TABLE comment_users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    public_name TEXT NOT NULL,
    email TEXT NOT NULL,
    ip_address TEXT,
    created_at TEXT NOT NULL
);
CREATE INDEX idx_comment_users_email_ip ON comment_users(email, ip_address);
