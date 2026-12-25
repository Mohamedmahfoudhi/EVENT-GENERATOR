package storage

import (
	"context"

	"github.com/minio/minio-go/v7"
)

// Clear removes the bucket of a test.
func (s *S3) Clear(ctx context.Context) error {
	return s.client.RemoveBucketWithOptions(ctx, s.bucket, minio.RemoveBucketOptions{ForceDelete: true})
}
