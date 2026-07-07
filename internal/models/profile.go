package models

type AttributionProfile struct {
	ID        int64     `json:"id"`
	SiteID    int64     `json:"site_id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Type      string    `json:"type"`
	CreatedAt Timestamp `json:"created_at"`
}

type ProfileMember struct {
	ProfileID int64 `json:"profile_id"`
	UserID    int64 `json:"user_id"`
}
