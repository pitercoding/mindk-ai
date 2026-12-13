package utils

import (
	"fmt"
	"io"
	"mime/multipart"
	"strings"

	"github.com/ledongthuc/pdf"
)

// ReadPDF extracts the plain text of a PDF. A PDF without a text layer, such
// as a scanned page, yields only whitespace.
func ReadPDF(file multipart.File) (text string, err error) {
	size, err := file.Seek(0, io.SeekEnd)
	if err != nil {
		return "", fmt.Errorf("failed to measure pdf: %w", err)
	}

	// The PDF library panics on some malformed files.
	defer func() {
		if recovered := recover(); recovered != nil {
			text, err = "", fmt.Errorf("%w: invalid pdf: %v", ErrUnreadableFile, recovered)
		}
	}()

	reader, err := pdf.NewReader(file, size)
	if err != nil {
		return "", fmt.Errorf("%w: failed to open pdf: %w", ErrUnreadableFile, err)
	}

	var content strings.Builder

	totalPages := reader.NumPage()

	for pageIndex := 1; pageIndex <= totalPages; pageIndex++ {
		page := reader.Page(pageIndex)

		if page.V.IsNull() {
			continue
		}

		pageText, err := page.GetPlainText(nil)
		if err != nil {
			return "", fmt.Errorf("%w: failed to extract pdf text: %w", ErrUnreadableFile, err)
		}

		content.WriteString(pageText)
		content.WriteString("\n")
	}

	// Fonts with unusual encodings can produce bytes that PostgreSQL rejects.
	return strings.ReplaceAll(strings.ToValidUTF8(content.String(), ""), "\x00", ""), nil
}
