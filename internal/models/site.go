package models

type Site struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Domain    string    `json:"domain"`
	OwnerID   int64     `json:"owner_id"`
	Theme     string    `json:"theme"`
	CreatedAt Timestamp `json:"created_at"`
}

type Session struct {
	Token     string    `json:"token"`
	UserID    int64     `json:"user_id"`
	ExpiresAt Timestamp `json:"expires_at"`
	IP        string    `json:"ip"`
}
