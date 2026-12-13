package utils

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"strings"
	"unicode/utf8"
)

var (
	// ErrUnsupportedFile means the extension is not one the app can read.
	ErrUnsupportedFile = errors.New("unsupported file type")

	// ErrUnreadableFile means the content does not match its extension, such
	// as a corrupted PDF or a binary file named .txt.
	ErrUnreadableFile = errors.New("unreadable file content")
)

// ReadFile extracts the text of an uploaded file. The extension must be in
// lower case and include the leading dot.
func ReadFile(file multipart.File, extension string) (string, error) {
	switch extension {
	case ".pdf":
		return ReadPDF(file)

	case ".md", ".txt":
		bytes, err := io.ReadAll(file)
		if err != nil {
			return "", fmt.Errorf("failed to read uploaded file: %w", err)
		}

		content := string(bytes)
		if !utf8.ValidString(content) || strings.ContainsRune(content, 0) {
			return "", fmt.Errorf("%w: not UTF-8 text", ErrUnreadableFile)
		}

		return content, nil

	default:
		return "", fmt.Errorf("%w: %s", ErrUnsupportedFile, extension)
	}
}
