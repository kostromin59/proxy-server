package proxyregistry

import "time"

type Record struct {
	Type      string    `json:"type,omitempty"`
	Country   string    `json:"country,omitempty"`
	Rotation  string    `json:"rotation,omitempty"`
	Source    string    `json:"source,omitempty"`
	Scheme    string    `json:"scheme,omitempty"`
	Username  string    `json:"username,omitempty"`
	Password  string    `json:"password,omitempty"`
	Host      string    `json:"host,omitempty"`
	Port      uint16    `json:"port,omitempty"`
	ExpiresAt time.Time `json:"expires_at,omitempty"`
}
