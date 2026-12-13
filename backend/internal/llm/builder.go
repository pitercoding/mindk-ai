package llm

import (
	"fmt"
	"strings"

	"github.com/pitercoding/mindk-ai/backend/internal/models"
)

// The limits below keep the prompt, and so the cost and latency of one answer,
// from growing with everything the user has ever written. Sizes are in bytes.
const (
	// maxNotesSize matches the largest note the API accepts, so the note
	// chosen in note mode always fits.
	maxNotesSize       = 50_000
	maxHistoryMessages = 10
	maxHistorySize     = 16_000
)

type ContextBuilder struct{}

func NewContextBuilder() *ContextBuilder {
	return &ContextBuilder{}
}

func (b *ContextBuilder) Build(
	question string,
	notes []models.Note,
	messages []models.ChatMessage,
	documentContext string,
) string {

	var builder strings.Builder

	builder.WriteString("SYSTEM INSTRUCTIONS:\n\n")

	builder.WriteString(
		"You are MindK AI, a knowledge management assistant. Answer the user's " +
			"question using only the KNOWLEDGE CONTEXT, DOCUMENT CONTEXT and " +
			"CONVERSATION HISTORY sections below - never external or general knowledge.\n\n",
	)

	builder.WriteString("Rules:\n")

	builder.WriteString("- Use only the notes, documents and conversation history shown below as your source of truth.\n")
	builder.WriteString("- Never assume a document, note or fact exists just because the user's question mentions or implies it - only trust what is explicitly shown below.\n")
	builder.WriteString("- If the answer is not explicitly available in the context, say plainly that the information is not available in the knowledge base. Do not guess, and do not fall back to general knowledge, even if you know the answer.\n")
	builder.WriteString("- When you do answer from the DOCUMENT CONTEXT, you may mention which document(s) it came from by name.\n")
	builder.WriteString("- Format responses using Markdown when useful.\n\n")

	builder.WriteString("CONVERSATION HISTORY:\n\n")

	messages = recentMessages(messages)

	if len(messages) == 0 {

		builder.WriteString("No previous conversation.\n\n")

	} else {

		for _, message := range messages {

			role := message.Role

			switch role {
			case "user":
				role = "User"
			case "assistant":
				role = "Assistant"
			}

			builder.WriteString(
				fmt.Sprintf("%s:\n%s\n\n", role, message.Content),
			)
		}
	}

	builder.WriteString("KNOWLEDGE CONTEXT:\n\n")

	if len(notes) == 0 {

		builder.WriteString("No notes available.\n\n")

	} else {

		included, omitted := fitNotes(notes)

		for _, note := range included {

			builder.WriteString(
				fmt.Sprintf(
					"Title: %s\nContent:\n%s\n\n",
					note.Title,
					note.Content,
				),
			)
		}

		if omitted > 0 {
			builder.WriteString(
				fmt.Sprintf(
					"(%d note(s) left out to fit the size limit. Say so if the answer is not in the notes above.)\n\n",
					omitted,
				),
			)
		}
	}

	builder.WriteString("DOCUMENT CONTEXT:\n\n")

	if documentContext == "" {

		builder.WriteString("No documents available.\n\n")

	} else {

		builder.WriteString(documentContext)
		builder.WriteString("\n\n")
	}

	builder.WriteString("USER QUESTION:\n\n")
	builder.WriteString(question)
	builder.WriteString("\n\nRESPONSE:\n")

	return builder.String()
}

// fitNotes picks, in the given order, the notes that fit in maxNotesSize and
// counts the ones left out. The first note is always included.
func fitNotes(notes []models.Note) ([]models.Note, int) {
	included := make([]models.Note, 0, len(notes))
	size := 0

	for _, note := range notes {
		noteSize := len(note.Title) + len(note.Content)

		if len(included) > 0 && size+noteSize > maxNotesSize {
			continue
		}

		included = append(included, note)
		size += noteSize
	}

	return included, len(notes) - len(included)
}

// recentMessages returns the latest messages, in chronological order, within
// both history limits. The latest one is always kept.
func recentMessages(messages []models.ChatMessage) []models.ChatMessage {
	start := len(messages)
	size := 0

	for start > 0 && len(messages)-start < maxHistoryMessages {
		size += len(messages[start-1].Content)

		if start < len(messages) && size > maxHistorySize {
			break
		}

		start--
	}

	return messages[start:]
}
