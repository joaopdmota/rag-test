package drive

import (
	"context"
	"fmt"
	"io"
	"github.com/joaopdmota/rag-test/internal/domain"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

type DriveClient struct {
	service *drive.Service
}

func NewDriveClient(ctx context.Context, credentialsFile string) (*DriveClient, error) {
	// Note: In a real scenario, we would use the credentialsFile correctly.
	// For this simulation, we assume the user provides a valid service account file.
	srv, err := drive.NewService(ctx, option.WithCredentialsFile(credentialsFile))
	if err != nil {
		return nil, fmt.Errorf("unable to retrieve Drive client: %w", err)
	}

	return &DriveClient{service: srv}, nil
}

func (c *DriveClient) List(ctx context.Context, folderID string) ([]domain.Document, error) {
	// Query for files in a specific folder or all files
	query := ""
	if folderID != "" {
		query = fmt.Sprintf("'%s' in parents", folderID)
	}

	r, err := c.service.Files.List().Context(ctx).
		Q(query).
		PageSize(100).
		Fields("nextPageToken, files(id, name, mimeType, md5Checksum, createdTime, modifiedTime)").
		Do()


	if err != nil {
		return nil, fmt.Errorf("unable to retrieve files: %w", err)
	}

	var docs []domain.Document
	for _, f := range r.Files {
		docs = append(docs, domain.Document{
			ID:          f.Id,
			Name:        f.Name,
			DriveFileID: f.Id,
			MimeType:    f.MimeType,
			Hash:        f.Md5Checksum,
		})
	}
	return docs, nil
}

func (c *DriveClient) GetFile(ctx context.Context, fileID string) (*domain.Document, error) {
	f, err := c.service.Files.Get(fileID).Context(ctx).
		Fields("id, name, mimeType, md5Checksum").
		Do()
	if err != nil {
		return nil, fmt.Errorf("unable to retrieve file: %w", err)
	}

	return &domain.Document{
		ID:          f.Id,
		Name:        f.Name,
		DriveFileID: f.Id,
		MimeType:    f.MimeType,
		Hash:        f.Md5Checksum,
	}, nil
}


func (c *DriveClient) Download(ctx context.Context, driveFileID string) ([]byte, error) {
	resp, err := c.service.Files.Get(driveFileID).Context(ctx).Download()
	if err != nil {
		return nil, fmt.Errorf("unable to download file: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("unable to read file content: %w", err)
	}

	return data, nil
}
