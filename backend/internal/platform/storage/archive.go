package storage

import (
	"archive/tar"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/minio/minio-go/v7"
)

// maxFile is far above the size of any picture the application stores.
const maxFile = 64 << 20

// Export writes every file of the bucket to a tar archive.
func (s *S3) Export(ctx context.Context, w io.Writer) (int, error) {
	ctx, cancel := context.WithCancel(ctx) // stops the listing when a file fails
	defer cancel()
	out, n := tar.NewWriter(w), 0
	for info := range s.client.ListObjects(ctx, s.bucket, minio.ListObjectsOptions{Recursive: true}) {
		if info.Err != nil {
			return n, fmt.Errorf("list files: %w", info.Err)
		}
		obj, err := s.Get(ctx, info.Key)
		if errors.Is(err, ErrNotFound) {
			continue // deleted since the listing
		}
		if err != nil {
			return n, err
		}
		err = out.WriteHeader(&tar.Header{Name: info.Key, Mode: 0o600, Size: obj.Size, ModTime: info.LastModified,
			PAXRecords: map[string]string{"INSTANTEVENT.type": obj.ContentType}})
		if err == nil {
			_, err = io.Copy(out, obj.Body)
		}
		_ = obj.Body.Close()
		if err != nil {
			return n, fmt.Errorf("archive %s: %w", info.Key, err)
		}
		n++
	}
	return n, out.Close()
}

// Import puts the files of an archive back. Files that exist under the same key are replaced, others stay.
func (s *S3) Import(ctx context.Context, r io.Reader) (int, error) {
	in, n := tar.NewReader(r), 0
	for {
		h, err := in.Next()
		if errors.Is(err, io.EOF) {
			return n, nil
		}
		if err != nil {
			return n, fmt.Errorf("read archive: %w", err)
		}
		if h.Typeflag != tar.TypeReg || h.Size > maxFile {
			return n, fmt.Errorf("read archive: unexpected entry %q", h.Name)
		}
		data, err := io.ReadAll(in)
		if err != nil {
			return n, fmt.Errorf("read archive: %w", err)
		}
		if err := s.Put(ctx, h.Name, h.PAXRecords["INSTANTEVENT.type"], data); err != nil {
			return n, err
		}
		n++
	}
}
