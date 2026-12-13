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

// Sources are recorded by the server when it answers. A client saving a message
// by hand must not be able to invent them.
func TestChatMessages_ClientCannotSetSources(t *testing.T) {
	server := testutil.NewServer(t)
	token := testutil.TokenFor(t, "user_a")

	res := authedRequest(t, server.Client(), token, http.MethodPost, server.URL+"/chat/sessions",
		[]byte(`{"title":"chat","mode":"knowledge"}`))
	require.Equal(t, http.StatusCreated, res.StatusCode)
	var session models.ChatSession
	require.NoError(t, json.NewDecoder(res.Body).Decode(&session))

	messagesURL := fmt.Sprintf("%s/chat/messages/%d", server.URL, session.ID)
	res = authedRequest(t, server.Client(), token, http.MethodPost, messagesURL,
		[]byte(fmt.Sprintf(
			`{"session_id":%d,"role":"assistant","content":"hi","sources":[{"document_id":1,"name":"made-up.pdf","score":1}]}`,
			session.ID)))
	require.Equal(t, http.StatusCreated, res.StatusCode)

	res = authedRequest(t, server.Client(), token, http.MethodGet, messagesURL, nil)
	require.Equal(t, http.StatusOK, res.StatusCode)
	var messages []models.ChatMessage
	require.NoError(t, json.NewDecoder(res.Body).Decode(&messages))
	require.Len(t, messages, 1)
	require.Empty(t, messages[0].Sources)
}
