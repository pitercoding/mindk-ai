package utils

import (
	"strings"
	"unicode/utf8"
)

// SplitIntoChunks divides text into chunks based on character count
// without breaking words.
func SplitIntoChunks(
	text string,
	chunkSize int,
) []string {

	text = strings.TrimSpace(text)

	if text == "" {
		return []string{}
	}

	if chunkSize <= 0 {
		chunkSize = 500
	}

	words := splitLongWords(strings.Fields(text), chunkSize)

	chunks := make([]string, 0)

	var builder strings.Builder

	currentSize := 0

	for _, word := range words {

		wordSize := len(word)

		additional := wordSize

		if currentSize > 0 {
			additional++
		}

		if currentSize+additional > chunkSize {

			if builder.Len() > 0 {
				chunks = append(
					chunks,
					builder.String(),
				)

				builder.Reset()
				currentSize = 0
			}
		}

		if currentSize > 0 {
			builder.WriteByte(' ')
			currentSize++
		}

		builder.WriteString(word)
		currentSize += wordSize
	}

	if builder.Len() > 0 {
		chunks = append(
			chunks,
			builder.String(),
		)
	}

	return chunks
}

// splitLongWords cuts words longer than maxSize bytes, on rune boundaries, so
// that text without spaces still yields chunks small enough to be embedded.
func splitLongWords(words []string, maxSize int) []string {
	result := make([]string, 0, len(words))

	for _, word := range words {
		for len(word) > maxSize {
			cut := maxSize
			for cut > 0 && !utf8.RuneStart(word[cut]) {
				cut--
			}

			if cut == 0 {
				break
			}

			result = append(result, word[:cut])
			word = word[cut:]
		}

		result = append(result, word)
	}

	return result
}
