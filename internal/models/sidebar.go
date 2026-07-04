package models

type Sidebar struct {
	ID        int64     `json:"id"`
	SiteID    int64     `json:"site_id"`
	Name      string    `json:"name"`
	Content   string    `json:"content"`
	Type      string    `json:"type"`
	SortOrder int       `json:"sort_order"`
	CreatedAt Timestamp `json:"created_at"`
}
