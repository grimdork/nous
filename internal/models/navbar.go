package models

type Navbar struct {
	ID             int64     `json:"id"`
	SiteID         int64     `json:"site_id"`
	Name           string    `json:"name"`
	PageTypeFilter string    `json:"page_type_filter"`
	CreatedAt      Timestamp `json:"created_at"`
}

type NavbarItem struct {
	ID        int64     `json:"id"`
	NavbarID  int64     `json:"navbar_id"`
	ParentID  *int64    `json:"parent_id"`
	Label     string    `json:"label"`
	URL       string    `json:"url"`
	PageID    *int64    `json:"page_id"`
	SortOrder int       `json:"sort_order"`
	Target    string    `json:"target"`
	CreatedAt Timestamp `json:"created_at"`
}
