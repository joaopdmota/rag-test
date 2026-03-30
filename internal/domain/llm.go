package domain

import "context"

type Embedder interface {
	GenerateEmbedding(ctx context.Context, text string) ([]float32, error)
}

type ChatModel interface {
	GenerateResponse(ctx context.Context, prompt string) (string, error)
}
