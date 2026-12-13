package llm

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestClient points a client at a local server, never at the real API.
func newTestClient(t *testing.T, handler http.HandlerFunc) *OpenAIClient {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client := NewOpenAIClient("test-key")
	client.baseURL = server.URL

	return client
}

func respond(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		w.Write([]byte(body))
	}
}

func TestOpenAIClientCreateEmbeddings(t *testing.T) {
	t.Run("sends every text in one request and orders vectors by index", func(t *testing.T) {
		requests := 0
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			requests++

			var request embeddingRequest
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&request))
			assert.Equal(t, []string{"first", "second"}, request.Input)
			assert.Equal(t, "/embeddings", r.URL.Path)

			w.Write([]byte(`{"data":[{"index":1,"embedding":[2]},{"index":0,"embedding":[1]}]}`))
		})

		vectors, err := client.CreateEmbeddings([]string{"first", "second"})

		require.NoError(t, err)
		assert.Equal(t, [][]float32{{1}, {2}}, vectors)
		assert.Equal(t, 1, requests)
	})

	t.Run("rejects incomplete or inconsistent responses", func(t *testing.T) {
		for _, body := range []string{
			`{"data":[{"index":0,"embedding":[1]}]}`,
			`{"data":[{"index":0,"embedding":[1]},{"index":0,"embedding":[1]}]}`,
			`{"data":[{"index":0,"embedding":[1]},{"index":5,"embedding":[1]}]}`,
		} {
			client := newTestClient(t, respond(http.StatusOK, body))

			_, err := client.CreateEmbeddings([]string{"first", "second"})

			assert.Error(t, err, body)
		}
	})

	t.Run("reports API errors", func(t *testing.T) {
		client := newTestClient(t, respond(http.StatusTooManyRequests, `{"error":"slow down"}`))

		_, err := client.CreateEmbeddings([]string{"first"})

		assert.ErrorContains(t, err, "status 429")
	})
}

func TestOpenAIClientTimeout(t *testing.T) {
	assert.Equal(t, requestTimeout, NewOpenAIClient("test-key").httpClient.Timeout)

	release := make(chan struct{})
	client := newTestClient(t, func(http.ResponseWriter, *http.Request) { <-release })
	// Cleanups run last in, first out: this unblocks the handler before Close.
	t.Cleanup(func() { close(release) })
	client.httpClient.Timeout = 50 * time.Millisecond

	_, err := client.Chat("hello")

	assert.ErrorContains(t, err, "openai request failed")
}
