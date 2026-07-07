package model

import "time"

type CreateEventDTO struct {
	ID   string
	Name string
	Date time.Time
	Data []byte
}
