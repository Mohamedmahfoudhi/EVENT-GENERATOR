package storage_test

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/google/uuid"

	"instantevent/internal/platform/config"
	"instantevent/internal/platform/storage"
	"instantevent/internal/testutil"
)

func TestS3RoundTrip(t *testing.T) {
	t.Parallel()
	s, err := storage.NewS3(config.Storage{Endpoint: testutil.Env(t, "TEST_S3_ENDPOINT"), Bucket: "ie-test",
		Region: "us-east-1", AccessKey: testutil.Env(t, "TEST_S3_ACCESS_KEY"), SecretKey: testutil.Env(t, "TEST_S3_SECRET_KEY")})
	if err != nil {
		t.Fatal(err)
	}
	ctx, key := context.Background(), "a/"+uuid.NewString()
	for range 2 { // the second call finds the bucket
		if err := s.EnsureBucket(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Put(ctx, key, "text/plain", []byte("hello")); err != nil {
		t.Fatal(err)
	}
	obj, err := s.Get(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(obj.Body)
	_ = obj.Body.Close()
	if string(data) != "hello" || obj.Size != 5 || obj.ContentType != "text/plain" {
		t.Fatalf("got %q, %+v", data, obj)
	}
	if err := s.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(ctx, key); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("after delete: %v", err)
	}
}
