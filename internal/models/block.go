package models

type IPBlock struct {
	IP        string     `json:"ip"`
	Reason    string     `json:"reason"`
	BlockedAt Timestamp  `json:"blocked_at"`
	ExpiresAt *Timestamp `json:"expires_at"`
}
