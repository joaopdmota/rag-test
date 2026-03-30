package usecase

import (
	"context"
	"crypto/sha256"
	"fmt"
	"github.com/joaopdmota/rag-test/internal/domain"
)

type IndexDocumentsUseCase struct {
	source     domain.DocumentSource
	embedder   domain.Embedder
	repository domain.ChunkRepository
}

func NewIndexDocumentsUseCase(
	source domain.DocumentSource,
	embedder domain.Embedder,
	repository domain.ChunkRepository,
) *IndexDocumentsUseCase {
	return &IndexDocumentsUseCase{
		source:     source,
		embedder:   embedder,
		repository: repository,
	}
}

func (uc *IndexDocumentsUseCase) Execute(ctx context.Context, folderID string, fileIDs []string) error {
	var docs []domain.Document
	var err error

	if len(fileIDs) > 0 {
		for _, id := range fileIDs {
			doc, err := uc.source.GetFile(ctx, id)
			if err != nil {
				return fmt.Errorf("failed to get file %s: %w", id, err)
			}
			docs = append(docs, *doc)
		}
	} else {
		docs, err = uc.source.List(ctx, folderID)
		if err != nil {
			return fmt.Errorf("failed to list documents: %w", err)
		}
	}



	for _, doc := range docs {
		// Skip folders
		if doc.MimeType == "application/vnd.google-apps.folder" {
			continue
		}

		content, err := uc.source.Download(ctx, doc.DriveFileID)

		if err != nil {
			return fmt.Errorf("failed to download document %s: %w", doc.Name, err)
		}

		// Simple hashing for idempotency check (simplified for now)
		hash := fmt.Sprintf("%x", sha256.Sum256(content))
		if hash == doc.Hash {
			continue
		}

		// Chunking logic (simplified)
		chunks := uc.createChunks(string(content), doc.ID)

		// Generate embeddings
		for i := range chunks {
			embedding, err := uc.embedder.GenerateEmbedding(ctx, chunks[i].Content)
			if err != nil {
				return fmt.Errorf("failed to generate embedding for chunk %d: %w", i, err)
			}
			chunks[i].Embedding = embedding
		}

		// Save chunks
		if err := uc.repository.Save(ctx, chunks); err != nil {
			return fmt.Errorf("failed to save chunks: %w", err)
		}
	}

	return nil
}

func (uc *IndexDocumentsUseCase) createChunks(content string, docID string) []domain.Chunk {
	// Simple fixed-size chunking for now
	// In a real scenario, this would be more sophisticated
	const chunkSize = 1000
	var chunks []domain.Chunk
	
	runes := []rune(content)
	for i := 0; i < len(runes); i += chunkSize {
		end := i + chunkSize
		if end > len(runes) {
			end = len(runes)
		}
		
		chunks = append(chunks, domain.Chunk{
			DocumentVersionID: docID, // Simplification: using docID as version ID for now
			Content:           string(runes[i:end]),
			ChunkIndex:        len(chunks),
		})
	}
	
	return chunks
}
