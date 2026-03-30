package domain

import (
	"context"
	"time"
)

type Document struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	DriveFileID string    `json:"drive_file_id"`
	Hash        string    `json:"hash"`
	MimeType    string    `json:"mime_type"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type DocumentVersion struct {
	ID          string    `json:"id"`
	DocumentID  string    `json:"document_id"`
	VersionHash string    `json:"version_hash"`
	IndexedAt   time.Time `json:"indexed_at"`
}

type DocumentSource interface {
	List(ctx context.Context, folderID string) ([]Document, error)
	GetFile(ctx context.Context, fileID string) (*Document, error)
	Download(ctx context.Context, driveFileID string) ([]byte, error)
}



