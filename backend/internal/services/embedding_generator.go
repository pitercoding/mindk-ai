package services

type EmbeddingGenerator interface {
	Generate(text string) ([]float32, error)
	// GenerateBatch returns one vector per text, in the same order.
	GenerateBatch(texts []string) ([][]float32, error)
}
