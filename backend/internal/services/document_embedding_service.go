package services

import (
	"encoding/json"

	"github.com/pitercoding/mindk-ai/backend/internal/models"
)

// embeddingBatchSize is the number of chunks sent per embedding request. With
// chunks of at most 500 bytes it stays well within the API limits.
const embeddingBatchSize = 100

type DocumentEmbeddingRepository interface {
	Create(documentEmbedding *models.DocumentEmbedding) error
	CreateMany([]models.DocumentEmbedding) error
	GetAll(userID string) ([]models.DocumentEmbedding, error)
}

type DocumentEmbeddingService struct {
	repo      DocumentEmbeddingRepository
	generator EmbeddingGenerator
}

func NewDocumentEmbeddingService(
	repo DocumentEmbeddingRepository,
	generator EmbeddingGenerator,
) *DocumentEmbeddingService {

	return &DocumentEmbeddingService{
		repo:      repo,
		generator: generator,
	}
}

func (s *DocumentEmbeddingService) Create(
	documentEmbedding *models.DocumentEmbedding,
) error {

	return s.repo.Create(documentEmbedding)
}

func (s *DocumentEmbeddingService) CreateMany(
	embeddings []models.DocumentEmbedding,
) error {

	return s.repo.CreateMany(embeddings)
}

func (s *DocumentEmbeddingService) GenerateForChunks(
	chunks []models.DocumentChunk,
) error {

	embeddings := make(
		[]models.DocumentEmbedding,
		0,
		len(chunks),
	)

	for start := 0; start < len(chunks); start += embeddingBatchSize {

		batch := chunks[start:min(start+embeddingBatchSize, len(chunks))]

		texts := make([]string, len(batch))
		for i, chunk := range batch {
			texts[i] = chunk.Content
		}

		vectors, err := s.generator.GenerateBatch(texts)
		if err != nil {
			return err
		}

		for i, chunk := range batch {

			jsonVector, err := json.Marshal(vectors[i])
			if err != nil {
				return err
			}

			embeddings = append(
				embeddings,
				models.DocumentEmbedding{
					ChunkID:   chunk.ID,
					Embedding: string(jsonVector),
				},
			)
		}
	}

	return s.repo.CreateMany(embeddings)
}

func (s *DocumentEmbeddingService) GetAll(userID string) ([]models.DocumentEmbedding, error) {
	return s.repo.GetAll(userID)
}
