package models

type Gallery struct {
	ID              int64     `json:"id"`
	SiteID          int64     `json:"site_id"`
	Title           string    `json:"title"`
	Slug            string    `json:"slug"`
	Description     string    `json:"description"`
	ThumbnailID     *int64    `json:"thumbnail_id"`
	CreatedAt       Timestamp `json:"created_at"`
	UpdatedAt       Timestamp `json:"updated_at"`
	CommentsEnabled bool      `json:"comments_enabled"`
}

type GalleryCategory struct {
	ID        int64  `json:"id"`
	GalleryID int64  `json:"gallery_id"`
	ParentID  *int64 `json:"parent_id"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	SortOrder int    `json:"sort_order"`
}

type GalleryMedia struct {
	ID         int64  `json:"id"`
	GalleryID  int64  `json:"gallery_id"`
	CategoryID *int64 `json:"category_id"`
	MediaID    int64  `json:"media_id"`
	SortOrder  int    `json:"sort_order"`
	Caption    string `json:"caption"`
	Filename   string `json:"filename"`
}
