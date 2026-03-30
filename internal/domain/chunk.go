package domain

import "context"

type Chunk struct {
	ID                string         `json:"id"`
	DocumentVersionID string         `json:"document_version_id"`
	Content           string         `json:"content"`
	Embedding         []float32      `json:"embedding"`
	Metadata          map[string]any `json:"metadata"`
	ChunkIndex        int            `json:"chunk_index"`
}

type ChunkRepository interface {
	Save(ctx context.Context, chunks []Chunk) error
	Search(ctx context.Context, embedding []float32, limit int) ([]Chunk, error)
	DeleteByDocumentID(ctx context.Context, documentID string) error
	Count(ctx context.Context) (int64, error)
}

