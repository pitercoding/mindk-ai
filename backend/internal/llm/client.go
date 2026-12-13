package llm

type Client interface {
	Chat(prompt string) (string, error)

	// CreateEmbeddings returns one vector per text, in the same order.
	CreateEmbeddings(texts []string) ([][]float32, error)
}
