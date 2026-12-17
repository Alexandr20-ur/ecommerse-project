package storage

import (
	"context"
	"io"
)

// ObjectStorage — абстракция S3-совместимого хранилища.
type ObjectStorage interface {
	Put(ctx context.Context, key string, body io.Reader, size int64, contentType string) error
	Get(ctx context.Context, key string) (io.ReadCloser, error)
}

func ReceiptKey(actID string) string {
	return "receipts/" + actID + ".jpg"
}

func ActPDFKey(actID string) string {
	return "acts/" + actID + ".pdf"
}
