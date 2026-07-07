package models

type Media struct {
	ID            int64     `json:"id"`
	SiteID        int64     `json:"site_id"`
	FolderID      *int64    `json:"folder_id"`
	Filename      string    `json:"filename"`
	OriginalName  string    `json:"original_name"`
	Path          string    `json:"path"`
	MimeType      string    `json:"mime_type"`
	SizeBytes     int64     `json:"size_bytes"`
	Width         int       `json:"width"`
	Height        int       `json:"height"`
	ThumbnailPath string    `json:"thumbnail_path"`
	AltText       string    `json:"alt_text"`
	Description   string    `json:"description"`
	UploadedBy    int64     `json:"uploaded_by"`
	CreatedAt     Timestamp `json:"created_at"`
}

type MediaFolder struct {
	ID        int64     `json:"id"`
	SiteID    int64     `json:"site_id"`
	Name      string    `json:"name"`
	ParentID  *int64    `json:"parent_id"`
	CreatedAt Timestamp `json:"created_at"`
}

type PageAttachment struct {
	ID        int64  `json:"id"`
	PageID    int64  `json:"page_id"`
	MediaID   int64  `json:"media_id"`
	Title     string `json:"title"`
	SortOrder int    `json:"sort_order"`
}

type MediaVersion struct {
	ID         int64     `json:"id"`
	MediaID    int64     `json:"media_id"`
	Version    int       `json:"version"`
	Filename   string    `json:"filename"`
	Path       string    `json:"path"`
	SizeBytes  int64     `json:"size_bytes"`
	UploadedBy int64     `json:"uploaded_by"`
	CreatedAt  Timestamp `json:"created_at"`
}
