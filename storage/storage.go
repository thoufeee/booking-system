package storage

import (
	"context"
	"mime/multipart"
)

// to store service image

type ImageStorage interface {
	Upload(
		ctx context.Context,
		file multipart.File,
		header *multipart.FileHeader,
	) (imageURL string, imageKey string, err error)

	Delete(ctx context.Context, imageKey string) error
}
