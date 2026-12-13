package llm

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/pitercoding/mindk-ai/backend/internal/models"
)

func TestContextBuilder_Build_FullContext(t *testing.T) {
	builder := NewContextBuilder()

	notes := []models.Note{
		{Title: "Project Roadmap", Content: "Ship the RAG pipeline by Q3."},
	}

	messages := []models.ChatMessage{
		{Role: "user", Content: "What is the roadmap?"},
		{Role: "assistant", Content: "The roadmap targets Q3."},
	}

	documentContext := "Source: spec.pdf\nThe API uses REST."

	prompt := builder.Build(
		"When is the deadline?",
		notes,
		messages,
		documentContext,
	)

	assert.Contains(t, prompt, "SYSTEM INSTRUCTIONS:")
	assert.Contains(t, prompt, "CONVERSATION HISTORY:")
	assert.Contains(t, prompt, "KNOWLEDGE CONTEXT:")
	assert.Contains(t, prompt, "DOCUMENT CONTEXT:")
	assert.Contains(t, prompt, "USER QUESTION:")
	assert.Contains(t, prompt, "RESPONSE:")

	assert.Contains(t, prompt, "Title: Project Roadmap")
	assert.Contains(t, prompt, "Ship the RAG pipeline by Q3.")

	assert.Contains(t, prompt, "User:\nWhat is the roadmap?")
	assert.Contains(t, prompt, "Assistant:\nThe roadmap targets Q3.")

	assert.Contains(t, prompt, documentContext)

	assert.Contains(t, prompt, "When is the deadline?")

	assert.True(t,
		strings.Index(prompt, "CONVERSATION HISTORY:") < strings.Index(prompt, "KNOWLEDGE CONTEXT:"),
		"conversation history should come before knowledge context",
	)
	assert.True(t,
		strings.Index(prompt, "KNOWLEDGE CONTEXT:") < strings.Index(prompt, "DOCUMENT CONTEXT:"),
		"knowledge context should come before document context",
	)
	assert.True(t,
		strings.Index(prompt, "DOCUMENT CONTEXT:") < strings.Index(prompt, "USER QUESTION:"),
		"document context should come before the user question",
	)
}

func TestContextBuilder_Build_EmptyContext(t *testing.T) {
	builder := NewContextBuilder()

	prompt := builder.Build(
		"Anything in the knowledge base?",
		[]models.Note{},
		[]models.ChatMessage{},
		"",
	)

	assert.Contains(t, prompt, "No previous conversation.")
	assert.Contains(t, prompt, "No notes available.")
	assert.Contains(t, prompt, "No documents available.")
	assert.Contains(t, prompt, "Anything in the knowledge base?")

	assert.NotContains(t, prompt, "Title:")
	assert.NotContains(t, prompt, "User:")
	assert.NotContains(t, prompt, "Assistant:")
}

func TestContextBuilder_Build_PartialContext(t *testing.T) {
	builder := NewContextBuilder()

	notes := []models.Note{
		{Title: "Meeting Notes", Content: "Discussed Q3 priorities."},
	}

	documentContext := "Source: handbook.pdf\nRemote work policy applies."

	prompt := builder.Build(
		"What did we discuss?",
		notes,
		[]models.ChatMessage{},
		documentContext,
	)

	assert.Contains(t, prompt, "No previous conversation.")

	assert.Contains(t, prompt, "Title: Meeting Notes")
	assert.Contains(t, prompt, "Discussed Q3 priorities.")
	assert.NotContains(t, prompt, "No notes available.")

	assert.Contains(t, prompt, documentContext)
	assert.NotContains(t, prompt, "No documents available.")
}

func TestContextBuilder_Build_LimitsNotes(t *testing.T) {
	// Notes arrive newest first, as the repository returns them.
	notes := []models.Note{
		{Title: "Newest", Content: strings.Repeat("a", 30_000)},
		{Title: "Too big to fit", Content: strings.Repeat("b", 30_000)},
		{Title: "Small and old", Content: "still fits"},
	}

	prompt := NewContextBuilder().Build("question", notes, nil, "")

	assert.Contains(t, prompt, "Title: Newest")
	assert.NotContains(t, prompt, "Title: Too big to fit")
	assert.Contains(t, prompt, "Title: Small and old")
	assert.Contains(t, prompt, "1 note(s) left out")
}

func TestContextBuilder_Build_KeepsASingleLargeNoteWhole(t *testing.T) {
	// The largest note the API accepts must reach the model untouched, since
	// in note mode it is the whole context.
	content := strings.Repeat("a", 50_000)

	prompt := NewContextBuilder().Build(
		"question",
		[]models.Note{{Title: "Big", Content: content}},
		nil,
		"",
	)

	assert.Contains(t, prompt, content)
	assert.NotContains(t, prompt, "left out")
}

func TestContextBuilder_Build_KeepsOnlyRecentHistory(t *testing.T) {
	messages := make([]models.ChatMessage, 14)
	for i := range messages {
		messages[i] = models.ChatMessage{Role: "user", Content: fmt.Sprintf("message-%02d", i)}
	}

	prompt := NewContextBuilder().Build("question", nil, messages, "")

	assert.NotContains(t, prompt, "message-03")
	assert.Contains(t, prompt, "message-04")
	assert.Contains(t, prompt, "message-13")
	assert.Less(t, strings.Index(prompt, "message-04"), strings.Index(prompt, "message-13"))
}

func TestContextBuilder_Build_LimitsHistorySize(t *testing.T) {
	messages := []models.ChatMessage{
		{Role: "user", Content: "oldest " + strings.Repeat("a", 10_000)},
		{Role: "assistant", Content: "newest " + strings.Repeat("b", 20_000)},
	}

	prompt := NewContextBuilder().Build("question", nil, messages, "")

	// The latest message is kept even when it alone is over the limit.
	assert.Contains(t, prompt, "newest ")
	assert.NotContains(t, prompt, "oldest ")
}
