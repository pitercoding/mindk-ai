package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/pitercoding/mindk-ai/backend/internal/models"
	"github.com/pitercoding/mindk-ai/backend/internal/testutil"
	"github.com/stretchr/testify/require"
)

// TestChat_NoteModeRejectsMissingOrForeignNote proves that a note-mode
// conversation cannot be started without a note the caller owns, and that the
// rejected request leaves no chat session behind.
func TestChat_NoteModeRejectsMissingOrForeignNote(t *testing.T) {
	server := testutil.NewServer(t)
	tokens := testutil.TokensFor(t, "user_a", "user_b")

	res := authedRequest(t, server.Client(), tokens["user_a"], http.MethodPost, server.URL+"/notes",
		[]byte(`{"title":"Private","content":"Only mine"}`))
	require.Equal(t, http.StatusCreated, res.StatusCode)

	var note models.Note
	require.NoError(t, json.NewDecoder(res.Body).Decode(&note))

	foreign := fmt.Sprintf(`{"message":"hi","mode":"note","note_id":%d}`, note.ID)

	cases := []struct {
		name   string
		path   string
		body   string
		status int
	}{
		{"chat without note_id", "/chat", `{"message":"hi","mode":"note"}`, http.StatusBadRequest},
		{"chat with unknown note", "/chat", `{"message":"hi","mode":"note","note_id":999}`, http.StatusNotFound},
		{"chat with another user's note", "/chat", foreign, http.StatusNotFound},
		{"session without note_id", "/chat/sessions", `{"title":"t","mode":"note"}`, http.StatusBadRequest},
		{"session with another user's note", "/chat/sessions",
			fmt.Sprintf(`{"title":"t","mode":"note","note_id":%d}`, note.ID), http.StatusNotFound},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := authedRequest(t, server.Client(), tokens["user_b"], http.MethodPost, server.URL+tc.path, []byte(tc.body))
			require.Equal(t, tc.status, res.StatusCode)
		})
	}

	res = authedRequest(t, server.Client(), tokens["user_b"], http.MethodGet, server.URL+"/chat/sessions", nil)
	require.Equal(t, http.StatusOK, res.StatusCode)

	var sessions []models.ChatSession
	require.NoError(t, json.NewDecoder(res.Body).Decode(&sessions))
	require.Empty(t, sessions, "rejected requests must not leave sessions behind")

	res = authedRequest(t, server.Client(), tokens["user_a"], http.MethodPost, server.URL+"/chat",
		[]byte(foreign))
	require.Equal(t, http.StatusOK, res.StatusCode, "the owner can chat about the note")
}

// TestChatSessions_CannotSwitchToNoteModeWithoutNote covers the update path,
// which changes the mode but never attaches a note.
func TestChatSessions_CannotSwitchToNoteModeWithoutNote(t *testing.T) {
	server := testutil.NewServer(t)
	token := testutil.TokenFor(t, "user_a")

	res := authedRequest(t, server.Client(), token, http.MethodPost, server.URL+"/chat/sessions",
		[]byte(`{"title":"My chat","mode":"knowledge"}`))
	require.Equal(t, http.StatusCreated, res.StatusCode)

	var session models.ChatSession
	require.NoError(t, json.NewDecoder(res.Body).Decode(&session))

	res = authedRequest(t, server.Client(), token, http.MethodPut,
		fmt.Sprintf("%s/chat/sessions/%d", server.URL, session.ID),
		[]byte(`{"title":"My chat","mode":"note"}`))
	require.Equal(t, http.StatusBadRequest, res.StatusCode)
}
