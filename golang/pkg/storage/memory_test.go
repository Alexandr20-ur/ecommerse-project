package storage

import (
	"bytes"
	"context"
	"io"
	"testing"
)

func TestMemoryStorage_PutGet(t *testing.T) {
	s := NewMemoryStorage()
	ctx := context.Background()
	key := ActPDFKey("abc")
	data := []byte("%PDF-test")

	if err := s.Put(ctx, key, bytes.NewReader(data), int64(len(data)), "application/pdf"); err != nil {
		t.Fatal(err)
	}
	rc, err := s.Get(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	got, _ := io.ReadAll(rc)
	if !bytes.Equal(got, data) {
		t.Fatalf("got %q", got)
	}
}
