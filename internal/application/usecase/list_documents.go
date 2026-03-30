package usecase

import (
	"context"
	"fmt"
	"github.com/joaopdmota/rag-test/internal/domain"
)

type ListDocumentsUseCase struct {
	source domain.DocumentSource
}

func NewListDocumentsUseCase(source domain.DocumentSource) *ListDocumentsUseCase {
	return &ListDocumentsUseCase{source: source}
}

func (uc *ListDocumentsUseCase) Execute(ctx context.Context, folderID string) ([]domain.Document, error) {
	docs, err := uc.source.List(ctx, folderID)
	if err != nil {
		return nil, fmt.Errorf("failed to list documents: %w", err)
	}
	return docs, nil
}
