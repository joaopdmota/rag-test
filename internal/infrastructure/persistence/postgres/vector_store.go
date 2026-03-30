package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"github.com/joaopdmota/rag-test/internal/domain"
	_ "github.com/lib/pq"
)

type VectorStore struct {
	db *sql.DB
}

func NewVectorStore(db *sql.DB) *VectorStore {
	return &VectorStore{db: db}
}

func (s *VectorStore) Save(ctx context.Context, chunks []domain.Chunk) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, "INSERT INTO chunks (document_version_id, content, embedding, chunk_index) VALUES ($1, $2, $3, $4)")
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, chunk := range chunks {
		embeddingStr := formatEmbedding(chunk.Embedding)
		_, err := stmt.ExecContext(ctx, chunk.DocumentVersionID, chunk.Content, embeddingStr, chunk.ChunkIndex)
		if err != nil {
			return fmt.Errorf("failed to insert chunk: %w", err)
		}
	}

	return tx.Commit()
}

func (s *VectorStore) Search(ctx context.Context, embedding []float32, limit int) ([]domain.Chunk, error) {
	embeddingStr := formatEmbedding(embedding)
	query := `
		SELECT id, document_version_id, content, chunk_index 
		FROM chunks 
		ORDER BY embedding <=> $1 
		LIMIT $2`

	rows, err := s.db.QueryContext(ctx, query, embeddingStr, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query chunks: %w", err)
	}
	defer rows.Close()

	var chunks []domain.Chunk
	for rows.Next() {
		var chunk domain.Chunk
		if err := rows.Scan(&chunk.ID, &chunk.DocumentVersionID, &chunk.Content, &chunk.ChunkIndex); err != nil {
			return nil, fmt.Errorf("failed to scan chunk: %w", err)
		}
		chunks = append(chunks, chunk)
	}

	return chunks, nil
}

func (s *VectorStore) DeleteByDocumentID(ctx context.Context, documentID string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM chunks WHERE document_version_id = $1", documentID)
	return err
}

func (s *VectorStore) Count(ctx context.Context) (int64, error) {
	var count int64
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM chunks").Scan(&count)
	return count, err
}


func formatEmbedding(embedding []float32) string {
	strs := make([]string, len(embedding))
	for i, f := range embedding {
		strs[i] = fmt.Sprintf("%f", f)
	}
	return "[" + strings.Join(strs, ",") + "]"
}
