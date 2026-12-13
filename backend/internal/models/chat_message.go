package models

import "time"

type ChatMessage struct {
	ID        int       `json:"id"`
	SessionID int       `json:"session_id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	// Sources lists the documents an assistant answer was based on.
	Sources []ChatSource `json:"sources,omitempty"`
}
