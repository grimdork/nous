package models

type ThemePageType struct {
	Body    string  `json:"body"`
	Sidebar *string `json:"sidebar,omitempty"`
}

type ThemeBundle struct {
	Name        string                   `json:"name"`
	Title       string                   `json:"title"`
	Version     string                   `json:"version"`
	Author      string                   `json:"author"`
	Description string                   `json:"description"`
	Components  map[string]string        `json:"components"`
	PageTypes   map[string]ThemePageType `json:"page_types"`
	CSS         []string                 `json:"css"`
}
