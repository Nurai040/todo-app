package backend

import (
	"time"

	"github.com/google/uuid"
)

type Task struct {
	ID        string    `json:"id"`
	Text      string    `json:"text"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

func NewTask(text string) Task {
	return Task{
		ID:        uuid.New().String(),
		Text:      text,
		Done:      false,
		CreatedAt: time.Now(),
	}
}
