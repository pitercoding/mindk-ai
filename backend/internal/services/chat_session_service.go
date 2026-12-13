package services

import (
	"database/sql"
	"errors"

	"github.com/pitercoding/mindk-ai/backend/internal/models"
)

var (
	// ErrNoteRequired means a note-mode session was requested without a note.
	ErrNoteRequired = errors.New("note_id is required for note mode")

	// ErrNoteNotFound means the note does not exist or belongs to someone else.
	ErrNoteNotFound = errors.New("note not found")
)

type ChatSessionRepository interface {
	Create(session *models.ChatSession) error
	GetAll(userID string) ([]models.ChatSession, error)
	GetByID(id int, userID string) (*models.ChatSession, error)
	Update(session *models.ChatSession) error
	Delete(id int, userID string) error
}

// NoteFinder looks up a note owned by the given user.
type NoteFinder interface {
	GetByID(id int, userID string) (*models.Note, error)
}

type ChatSessionService struct {
	repo  ChatSessionRepository
	notes NoteFinder
}

func NewChatSessionService(repo ChatSessionRepository, notes NoteFinder) *ChatSessionService {
	return &ChatSessionService{
		repo:  repo,
		notes: notes,
	}
}

// Create stores a new session. A note-mode session must point to a note owned
// by the session's user; other modes never keep a note.
func (s *ChatSessionService) Create(session *models.ChatSession) error {
	if session.Mode != "note" {
		session.NoteID = nil
		return s.repo.Create(session)
	}

	if session.NoteID == nil {
		return ErrNoteRequired
	}

	if _, err := findNote(s.notes, *session.NoteID, session.UserID); err != nil {
		return err
	}

	return s.repo.Create(session)
}

func (s *ChatSessionService) GetAll(userID string) ([]models.ChatSession, error) {
	return s.repo.GetAll(userID)
}

func (s *ChatSessionService) GetByID(id int, userID string) (*models.ChatSession, error) {
	return s.repo.GetByID(id, userID)
}

// Update changes title and mode. The note is set only on creation, so a
// session without one cannot be switched to note mode.
func (s *ChatSessionService) Update(session *models.ChatSession) error {
	if session.Mode == "note" {
		current, err := s.repo.GetByID(session.ID, session.UserID)
		if err != nil {
			return err
		}

		if current.Mode != "note" && current.NoteID == nil {
			return ErrNoteRequired
		}
	}

	return s.repo.Update(session)
}

func (s *ChatSessionService) Delete(id int, userID string) error {
	return s.repo.Delete(id, userID)
}

// findNote returns the user's note, translating a missing one into
// ErrNoteNotFound.
func findNote(notes NoteFinder, id int, userID string) (*models.Note, error) {
	note, err := notes.GetByID(id, userID)

	if errors.Is(err, sql.ErrNoRows) || (err == nil && note == nil) {
		return nil, ErrNoteNotFound
	}

	if err != nil {
		return nil, err
	}

	return note, nil
}
