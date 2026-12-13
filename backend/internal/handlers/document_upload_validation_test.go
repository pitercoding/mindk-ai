package handlers

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pitercoding/mindk-ai/backend/internal/handlers/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func upload(t *testing.T, filename string, content []byte) (*httptest.ResponseRecorder, *mocks.FakeDocumentService) {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("file", filename)
	require.NoError(t, err)
	_, err = part.Write(content)
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	request := httptest.NewRequest(http.MethodPost, "/documents/upload", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request = withUserID(request, testUserID)

	service := &mocks.FakeDocumentService{}
	response := httptest.NewRecorder()
	NewDocumentHandler(service).UploadDocument(response, request)

	return response, service
}

func TestDocumentHandlerUploadDocument_Rejects(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		content  []byte
		status   int
	}{
		{"unsupported type", "image.png", []byte("x"), http.StatusUnsupportedMediaType},
		{"no extension", "README", []byte("x"), http.StatusUnsupportedMediaType},
		{"empty file", "empty.txt", nil, http.StatusUnprocessableEntity},
		{"whitespace only", "blank.md", []byte(" \n\t "), http.StatusUnprocessableEntity},
		{"binary content", "binary.txt", []byte("abc\x00def"), http.StatusUnprocessableEntity},
		{"not UTF-8", "latin1.txt", []byte("caf\xe9"), http.StatusUnprocessableEntity},
		{"broken pdf", "broken.pdf", []byte("this is not a pdf"), http.StatusUnprocessableEntity},
		{"long name", strings.Repeat("a", maxDocumentNameLength) + ".txt", []byte("x"), http.StatusBadRequest},
		{"text over the limit", "big.txt", []byte(strings.Repeat("a", 200_001)), http.StatusRequestEntityTooLarge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response, service := upload(t, tt.filename, tt.content)

			assert.Equal(t, tt.status, response.Code, response.Body.String())
			assert.False(t, service.Created)
		})
	}
}

func TestDocumentHandlerUploadDocument_Accepts(t *testing.T) {
	t.Run("upper case extension, stored in lower case", func(t *testing.T) {
		response, service := upload(t, "NOTES.TXT", []byte("hello"))

		require.Equal(t, http.StatusCreated, response.Code, response.Body.String())
		assert.Equal(t, "NOTES.TXT", service.Document.Name)
		assert.Equal(t, ".txt", service.Document.Type)
	})

	t.Run("text at the limit counts characters, not bytes", func(t *testing.T) {
		response, _ := upload(t, "big.txt", []byte(strings.Repeat("é", 200_000)))

		assert.Equal(t, http.StatusCreated, response.Code, response.Body.String())
	})
}

func TestDocumentHandlerCreateDocument_RejectsInvalidContent(t *testing.T) {
	tests := []struct {
		name    string
		content string
		status  int
	}{
		{"whitespace only", "  \n ", http.StatusBadRequest},
		{"null character", "abc\x00def", http.StatusBadRequest},
		{"over the limit", strings.Repeat("a", 200_001), http.StatusRequestEntityTooLarge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, err := json.Marshal(map[string]string{"name": "a.txt", "content": tt.content})
			require.NoError(t, err)

			request := httptest.NewRequest(http.MethodPost, "/documents", bytes.NewReader(body))
			request = withUserID(request, testUserID)

			service := &mocks.FakeDocumentService{}
			response := httptest.NewRecorder()
			NewDocumentHandler(service).CreateDocument(response, request)

			assert.Equal(t, tt.status, response.Code, response.Body.String())
			assert.False(t, service.Created)
		})
	}
}
