package utils

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testFile satisfies multipart.File on top of a strings.Reader.
type testFile struct {
	*strings.Reader
}

func (testFile) Close() error { return nil }

// failingFile always fails to read, to exercise the error path.
type failingFile struct {
	testFile
}

func (failingFile) Read([]byte) (int, error) { return 0, errors.New("disk on fire") }

func TestReadFile(t *testing.T) {
	t.Run("reads markdown and text files as they are", func(t *testing.T) {
		for _, ext := range []string{".md", ".txt"} {
			got, err := ReadFile(testFile{strings.NewReader("# hello\nworld")}, ext)

			require.NoError(t, err, ext)
			assert.Equal(t, "# hello\nworld", got, ext)
		}
	})

	t.Run("rejects unsupported extensions", func(t *testing.T) {
		got, err := ReadFile(testFile{strings.NewReader("x")}, ".exe")

		require.Error(t, err)
		assert.Contains(t, err.Error(), "unsupported file type: .exe")
		assert.Empty(t, got)
	})

	t.Run("wraps read errors", func(t *testing.T) {
		_, err := ReadFile(failingFile{testFile{strings.NewReader("x")}}, ".txt")

		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to read uploaded file")
	})
}

func TestReadFile_Unreadable(t *testing.T) {
	// The xref table points at the wrong offset, which makes the PDF library
	// panic instead of returning an error.
	wrongOffsetPDF := "%PDF-1.4\n" +
		"1 0 obj\n<< /Type /Catalog >>\nendobj\n" +
		"xref\n0 2\n0000000000 65535 f \n0000000003 00000 n \n" +
		"trailer\n<< /Size 2 /Root 1 0 R >>\n" +
		"startxref\n45\n%%EOF"

	tests := []struct {
		name      string
		extension string
		content   string
	}{
		{"binary text file", ".txt", "abc\x00def"},
		{"invalid UTF-8", ".md", "caf\xe9"},
		{"not a pdf", ".pdf", "this is not a pdf"},
		{"malformed pdf", ".pdf", wrongOffsetPDF},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ReadFile(testFile{strings.NewReader(tt.content)}, tt.extension)

			require.ErrorIs(t, err, ErrUnreadableFile)
			assert.Empty(t, got)
		})
	}
}
