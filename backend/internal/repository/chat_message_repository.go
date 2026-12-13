package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/pitercoding/mindk-ai/backend/internal/models"
)

type ChatMessageRepository struct {
	DB *sql.DB
}

func NewChatMessageRepository(db *sql.DB) *ChatMessageRepository {
	return &ChatMessageRepository{
		DB: db,
	}
}

func (r *ChatMessageRepository) Save(
	message *models.ChatMessage,
) error {

	// Stored as NULL when there are none.
	var sources sql.NullString

	if len(message.Sources) > 0 {
		encoded, err := json.Marshal(message.Sources)
		if err != nil {
			return fmt.Errorf("failed to encode message sources: %w", err)
		}

		sources = sql.NullString{String: string(encoded), Valid: true}
	}

	query := `
		INSERT INTO chat_messages (
			session_id,
			role,
			content,
			sources
		)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	err := r.DB.QueryRow(
		query,
		message.SessionID,
		message.Role,
		message.Content,
		sources,
	).Scan(&message.ID)

	if err != nil {
		return err
	}

	return nil
}

func (r *ChatMessageRepository) GetBySessionID(
	sessionID int,
) ([]models.ChatMessage, error) {

	query := `
		SELECT
			id,
			session_id,
			role,
			content,
			created_at,
			sources
		FROM chat_messages
		WHERE session_id = $1
		ORDER BY created_at ASC
	`

	rows, err := r.DB.Query(
		query,
		sessionID,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	messages := make([]models.ChatMessage, 0)

	for rows.Next() {

		var message models.ChatMessage
		var sources sql.NullString

		err := rows.Scan(
			&message.ID,
			&message.SessionID,
			&message.Role,
			&message.Content,
			&message.CreatedAt,
			&sources,
		)

		if err != nil {
			return nil, err
		}

		if sources.Valid {
			if err := json.Unmarshal([]byte(sources.String), &message.Sources); err != nil {
				return nil, fmt.Errorf("failed to decode sources of message %d: %w", message.ID, err)
			}
		}

		messages = append(
			messages,
			message,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return messages, nil
}
