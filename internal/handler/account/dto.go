package account

import "time"

type DTO struct {
	Login     string    `json:"login,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

type CreateDTO struct {
	Login    string `json:"login,omitempty"`
	Password string `json:"password,omitempty"`
}

type RefreshPasswordDTO struct {
	Password string `json:"password,omitempty"`
}
