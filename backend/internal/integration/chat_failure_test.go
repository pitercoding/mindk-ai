package integration

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/pitercoding/mindk-ai/backend/internal/models"
	"github.com/pitercoding/mindk-ai/backend/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The client only learns the id of a new conversation from a successful answer.
// If the answer fails, keeping the conversation would leave it orphaned, and a
// retry would create a second one.
func TestChat_FailedFirstQuestionLeavesNoConversation(t *testing.T) {
	server := testutil.NewServer(t)
	token := testutil.TokenFor(t, "user_a")

	// The application enables this for SQLite; the test server does not.
	_, err := server.DB.Exec("PRAGMA foreign_keys = ON")
	require.NoError(t, err)

	server.LLM.Err = errors.New("openai is down")

	res := authedRequest(t, server.Client(), token, http.MethodPost, server.URL+"/chat",
		[]byte(`{"message":"hi","mode":"knowledge","title":"hi"}`))
	require.Equal(t, http.StatusInternalServerError, res.StatusCode)

	for _, table := range []string{"chat_sessions", "chat_messages"} {
		var count int
		require.NoError(t, server.DB.QueryRow("SELECT COUNT(*) FROM "+table).Scan(&count))
		assert.Zero(t, count, table)
	}
}

func TestChat_FailedFollowUpKeepsTheConversationAndTheQuestion(t *testing.T) {
	server := testutil.NewServer(t)
	token := testutil.TokenFor(t, "user_a")

	res := authedRequest(t, server.Client(), token, http.MethodPost, server.URL+"/chat",
		[]byte(`{"message":"first","mode":"knowledge"}`))
	require.Equal(t, http.StatusOK, res.StatusCode)

	var answer models.ChatResponse
	require.NoError(t, json.NewDecoder(res.Body).Decode(&answer))

	server.LLM.Err = errors.New("openai is down")

	res = authedRequest(t, server.Client(), token, http.MethodPost, server.URL+"/chat",
		[]byte(fmt.Sprintf(`{"session_id":%d,"message":"second"}`, answer.SessionID)))
	require.Equal(t, http.StatusInternalServerError, res.StatusCode)

	res = authedRequest(t, server.Client(), token, http.MethodGet,
		fmt.Sprintf("%s/chat/messages/%d", server.URL, answer.SessionID), nil)
	require.Equal(t, http.StatusOK, res.StatusCode)

	var messages []models.ChatMessage
	require.NoError(t, json.NewDecoder(res.Body).Decode(&messages))

	contents := make([]string, len(messages))
	for i, message := range messages {
		contents[i] = message.Content
	}
	assert.ElementsMatch(t, []string{"first", "test answer", "second"}, contents)
}
