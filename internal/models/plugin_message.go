package models

type PluginMessage struct {
	ID              int64      `json:"id"`
	SiteID          int64      `json:"site_id"`
	PluginID        string     `json:"plugin_id"`
	PageID          *int64     `json:"page_id,omitempty"`
	FromName        string     `json:"from_name"`
	FromEmail       string     `json:"from_email"`
	Subject         string     `json:"subject"`
	Body            string     `json:"body"`
	RawData         string     `json:"raw_data"`
	SenderIP        string     `json:"sender_ip"`
	RecipientUserID *int64     `json:"recipient_user_id,omitempty"`
	Status          string     `json:"status"`
	CreatedAt       Timestamp  `json:"created_at"`
}
