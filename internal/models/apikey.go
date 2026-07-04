package models

type APIKey struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	SiteID     int64      `json:"site_id"`
	KeyPrefix  string     `json:"key_prefix"`
	SecretHash string     `json:"-"`
	Name       string     `json:"name"`
	Enabled    bool       `json:"enabled"`
	LastUsed   *Timestamp `json:"last_used"`
	CreatedAt  Timestamp  `json:"created_at"`
}
