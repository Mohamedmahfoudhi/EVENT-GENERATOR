package storage_test

import (
	"bytes"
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

func TestArchive(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	open := func() *storage.S3 {
		s, err := storage.NewS3(config.Storage{Endpoint: testutil.Env(t, "TEST_S3_ENDPOINT"), Bucket: "ie-test-" + uuid.NewString()[:8],
			Region: "us-east-1", AccessKey: testutil.Env(t, "TEST_S3_ACCESS_KEY"), SecretKey: testutil.Env(t, "TEST_S3_SECRET_KEY")})
		if err != nil {
			t.Fatal(err)
		}
		if err := s.EnsureBucket(ctx); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = s.Clear(ctx) })
		return s
	}
	from, to := open(), open()
	want := map[string][]byte{"events/a/images/1.png": []byte("one"), "organizations/b/logo/2.jpg": bytes.Repeat([]byte("two"), 5000)}
	for key, data := range want {
		if err := from.Put(ctx, key, "image/png", data); err != nil {
			t.Fatal(err)
		}
	}
	var archive bytes.Buffer
	if n, err := from.Export(ctx, &archive); err != nil || n != len(want) {
		t.Fatalf("exported %d: %v", n, err)
	}
	half := archive.Bytes()[:archive.Len()/2]
	if n, err := to.Import(ctx, &archive); err != nil || n != len(want) {
		t.Fatalf("imported %d: %v", n, err)
	}
	for key, data := range want {
		obj, err := to.Get(ctx, key)
		if err != nil {
			t.Fatal(err)
		}
		got, _ := io.ReadAll(obj.Body)
		_ = obj.Body.Close()
		if !bytes.Equal(got, data) || obj.ContentType != "image/png" {
			t.Errorf("%s came back different, as %s", key, obj.ContentType)
		}
	}
	if _, err := to.Import(ctx, bytes.NewReader(half)); err == nil {
		t.Error("a truncated archive was accepted")
	}
}
