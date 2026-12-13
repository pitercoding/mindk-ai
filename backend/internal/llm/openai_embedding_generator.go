package llm

type OpenAIEmbeddingGenerator struct {
	client Client
}

func NewOpenAIEmbeddingGenerator(
	client Client,
) *OpenAIEmbeddingGenerator {

	return &OpenAIEmbeddingGenerator{
		client: client,
	}
}

func (g *OpenAIEmbeddingGenerator) Generate(
	text string,
) ([]float32, error) {

	vectors, err := g.client.CreateEmbeddings([]string{text})
	if err != nil {
		return nil, err
	}

	return vectors[0], nil
}

func (g *OpenAIEmbeddingGenerator) GenerateBatch(
	texts []string,
) ([][]float32, error) {

	return g.client.CreateEmbeddings(texts)
}
