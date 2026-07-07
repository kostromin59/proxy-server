package event

import (
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID        string    `json:"id"`
	EventName string    `json:"event_name"`
	CreatedAt time.Time `json:"created_at"`
}

func NewEvent(name string) Event {
	id := uuid.New()
	return Event{
		ID:        id.String(),
		EventName: name,
		CreatedAt: time.Now(),
	}
}
