UPDATE users SET role = 'administrator' WHERE role = 'admin';
UPDATE users SET role = 'contributor' WHERE role = 'user';

CREATE TABLE IF NOT EXISTS attribution_profiles (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    site_id INTEGER NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    slug TEXT NOT NULL DEFAULT '',
    type TEXT NOT NULL DEFAULT 'personal',
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    UNIQUE(site_id, slug)
);

CREATE TABLE IF NOT EXISTS profile_members (
    profile_id INTEGER NOT NULL REFERENCES attribution_profiles(id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    PRIMARY KEY (profile_id, user_id)
);

ALTER TABLE pages ADD COLUMN attribution_profile_id INTEGER REFERENCES attribution_profiles(id);

INSERT INTO attribution_profiles (site_id, name, slug, type)
SELECT s.id, COALESCE(u.display_name, u.email), 'profile-' || u.id, 'personal'
FROM users u
CROSS JOIN sites s;

INSERT INTO profile_members (profile_id, user_id)
SELECT ap.id, u.id
FROM attribution_profiles ap
JOIN users u ON ap.slug = 'profile-' || u.id
WHERE ap.type = 'personal';

UPDATE pages SET attribution_profile_id = (
    SELECT id FROM attribution_profiles ap
    WHERE ap.site_id = pages.site_id AND ap.slug = 'profile-' || pages.author_id AND ap.type = 'personal'
);
