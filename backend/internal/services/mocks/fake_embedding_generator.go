package mocks

type FakeEmbeddingGenerator struct {
	Called bool
	Texts  []string
	Vector []float32
	Err    error

	BatchSizes []int
}

func (f *FakeEmbeddingGenerator) GenerateBatch(
	texts []string,
) ([][]float32, error) {

	f.Called = true
	f.BatchSizes = append(f.BatchSizes, len(texts))
	f.Texts = append(f.Texts, texts...)

	if f.Err != nil {
		return nil, f.Err
	}

	vectors := make([][]float32, len(texts))
	for i := range vectors {
		vectors[i] = f.Vector
	}

	return vectors, nil
}

func (f *FakeEmbeddingGenerator) Generate(
	text string,
) ([]float32, error) {

	f.Called = true

	f.Texts = append(
		f.Texts,
		text,
	)

	if f.Err != nil {
		return nil, f.Err
	}

	return f.Vector, nil
}
