package models

type Page struct {
	ID                   int64      `json:"id"`
	SiteID               int64      `json:"site_id"`
	Type                 string     `json:"type"`
	Title                string     `json:"title"`
	Slug                 string     `json:"slug"`
	Path                 string     `json:"path"`
	IsHome               bool       `json:"is_home"`
	Content              string     `json:"content"`
	FeaturedMediaID      *int64     `json:"featured_media_id"`
	AuthorID             int64      `json:"author_id"`
	Status               string     `json:"status"`
	Template             string     `json:"template"`
	AttributionProfileID *int64     `json:"attribution_profile_id"`
	ShowNavbar           bool       `json:"show_navbar"`
	SidebarMode          string     `json:"sidebar_mode"`
	AttachmentsTitle     string     `json:"attachments_title"`
	GalleryID            *int64     `json:"gallery_id"`
	GalleryType          string     `json:"gallery_type"`
	SidebarPos           string     `json:"sidebar_pos"`
	BlogStyle            string     `json:"blog_style"`
	PostsPerPage         int        `json:"posts_per_page"`
	Meta                 string     `json:"meta"`
	PublishedAt          *Timestamp `json:"published_at"`
	CreatedAt            Timestamp  `json:"created_at"`
	UpdatedAt            Timestamp  `json:"updated_at"`
	CategoryIDs          []int64    `json:"category_ids,omitempty"`
	CommentsEnabled      bool       `json:"comments_enabled"`
}

func (p *Page) SidebarModeOrDefault() string {
	if p.SidebarMode != "" {
		return p.SidebarMode
	}
	return "categories"
}
