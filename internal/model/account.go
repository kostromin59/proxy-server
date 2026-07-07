package model

import "time"

type AccountID string

type Account struct {
	Login     string
	CreatedAt time.Time
}

type AccountWithHash struct {
	Account
	Hash string
}
