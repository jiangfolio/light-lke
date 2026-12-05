package llm

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/jiangbyte/light-gozero/common/storage"
	bizfile "github.com/jiangbyte/light-gozero/service/portal/api/internal/model/biz/file"
)

func TestImageDataURLFromLocalStore(t *testing.T) {
	store, err := storage.New(storage.Config{
		Provider:            storage.ProviderLocal,
		AccessMode:          storage.AccessPrivate,
		ChunkSizeBytes:      1 << 20,
		MaxObjectBytes:      10 << 20,
		UploadExpireSeconds: 3600,
		Local:               storage.LocalConfig{Root: t.TempDir()},
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	key := "demo/a.png"
	payload := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 1, 2, 3, 4}
	sum := sha256.Sum256(payload)
	hash := hex.EncodeToString(sum[:])
	uploadID, err := store.Initiate(ctx, key, storage.InitiateOpts{ContentType: "image/png"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.PutPart(ctx, key, uploadID, 1, bytes.NewReader(payload), int64(len(payload)), hash); err != nil {
		t.Fatal(err)
	}
	integ, err := storage.BuildIntegrity(1<<20, []string{hash}, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Complete(ctx, key, uploadID, nil, integ.MerkleSHA256); err != nil {
		t.Fatal(err)
	}
	f := bizfile.BizFile{
		ObjectKey:    key,
		OriginalName: "a.png",
		ContentType:  "image/png",
		SizeBytes:    uint64(len(payload)),
	}
	url, err := imageDataURL(ctx, store, f)
	if err != nil {
		t.Fatal(err)
	}
	prefix := "data:image/png;base64,"
	if !strings.HasPrefix(url, prefix) {
		t.Fatalf("want data url, got %q", url)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(url, prefix))
	if err != nil || !bytes.Equal(raw, payload) {
		t.Fatalf("roundtrip err=%v", err)
	}
}
