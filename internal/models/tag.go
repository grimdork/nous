package models

type Tag struct {
	ID     int64  `json:"id"`
	SiteID int64  `json:"site_id"`
	Name   string `json:"name"`
	Slug   string `json:"slug"`
}
