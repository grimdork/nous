-- Add comments_enabled to pages and galleries
CREATE TABLE IF NOT EXISTS galleries (
    id BIGSERIAL PRIMARY KEY,
    site_id BIGINT NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
    title TEXT NOT NULL DEFAULT '',
    slug TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    thumbnail_id BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

ALTER TABLE pages ADD COLUMN comments_enabled BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE galleries ADD COLUMN comments_enabled BOOLEAN NOT NULL DEFAULT FALSE;

-- Create comment_users table
CREATE TABLE comment_users (
    id SERIAL PRIMARY KEY,
    public_name TEXT NOT NULL,
    email TEXT NOT NULL,
    ip_address TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_comment_users_email_ip ON comment_users(email, ip_address);
