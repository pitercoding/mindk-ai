package services

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/pitercoding/mindk-ai/backend/internal/models"
	"github.com/pitercoding/mindk-ai/backend/internal/services/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stubChatSessionRepository records the writes made by ChatSessionService.
type stubChatSessionRepository struct {
	ChatSessionRepository

	current *models.ChatSession
	created []models.ChatSession
	updated []models.ChatSession
}

func (r *stubChatSessionRepository) Create(session *models.ChatSession) error {
	r.created = append(r.created, *session)
	return nil
}

func (r *stubChatSessionRepository) GetByID(int, string) (*models.ChatSession, error) {
	return r.current, nil
}

func (r *stubChatSessionRepository) Update(session *models.ChatSession) error {
	r.updated = append(r.updated, *session)
	return nil
}

func TestChatSessionServiceCreate(t *testing.T) {
	databaseErr := errors.New("database error")

	tests := []struct {
		name    string
		mode    string
		noteID  *int
		note    *models.Note
		noteErr error
		wantErr error
		wantID  *int
	}{
		{name: "knowledge session drops the note", mode: "knowledge", noteID: intPtr(10)},
		{name: "note session keeps an owned note", mode: "note", noteID: intPtr(10), note: &models.Note{ID: 10}, wantID: intPtr(10)},
		{name: "note session without note_id", mode: "note", wantErr: ErrNoteRequired},
		{name: "note that is not the user's", mode: "note", noteID: intPtr(10), noteErr: sql.ErrNoRows, wantErr: ErrNoteNotFound},
		{name: "note lookup failure", mode: "note", noteID: intPtr(10), noteErr: databaseErr, wantErr: databaseErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &stubChatSessionRepository{}
			service := NewChatSessionService(repo, &mocks.FakeNoteProvider{Note: tt.note, Err: tt.noteErr})

			err := service.Create(&models.ChatSession{UserID: "user_1", Mode: tt.mode, NoteID: tt.noteID})

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Empty(t, repo.created)
				return
			}

			require.NoError(t, err)
			require.Len(t, repo.created, 1)
			assert.Equal(t, tt.wantID, repo.created[0].NoteID)
		})
	}
}

func TestChatSessionServiceUpdate(t *testing.T) {
	tests := []struct {
		name    string
		current models.ChatSession
		mode    string
		wantErr error
	}{
		{name: "rename a knowledge session", current: models.ChatSession{Mode: "knowledge"}, mode: "knowledge"},
		{name: "rename a note session", current: models.ChatSession{Mode: "note", NoteID: intPtr(10)}, mode: "note"},
		{name: "switch to note mode without a note", current: models.ChatSession{Mode: "knowledge"}, mode: "note", wantErr: ErrNoteRequired},
		// Sessions created before the note was validated can still be renamed.
		{name: "rename a note session without a note", current: models.ChatSession{Mode: "note"}, mode: "note"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &stubChatSessionRepository{current: &tt.current}
			service := NewChatSessionService(repo, &mocks.FakeNoteProvider{})

			err := service.Update(&models.ChatSession{ID: 1, UserID: "user_1", Mode: tt.mode})

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Empty(t, repo.updated)
				return
			}

			require.NoError(t, err)
			assert.Len(t, repo.updated, 1)
		})
	}
}

func TestChatServiceAsk_InvalidNoteSavesNoMessage(t *testing.T) {
	tests := []struct {
		name    string
		noteID  *int
		noteErr error
		wantErr error
	}{
		{name: "session without a note", wantErr: ErrNoteRequired},
		{name: "note no longer available", noteID: intPtr(10), noteErr: sql.ErrNoRows, wantErr: ErrNoteNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			messages := &mocks.FakeChatMessageService{}
			service := NewChatService(
				&mocks.FakeNoteProvider{Err: tt.noteErr},
				&mocks.FakeChatSessionService{Session: &models.ChatSession{ID: 1, Mode: "note", NoteID: tt.noteID}},
				&mocks.FakeDocumentContextProvider{},
				messages,
				&mocks.FakeLLMClient{},
			)

			_, _, _, err := service.Ask("user_1", 1, "Explain this", "", nil, "")

			assert.ErrorIs(t, err, tt.wantErr)
			assert.Empty(t, messages.Saved)
		})
	}
}
