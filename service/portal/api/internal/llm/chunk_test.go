package llm

import "testing"

func TestChunkText(t *testing.T) {
	chunks := ChunkText("你好世界" + string(make([]rune, 2000)))
	if len(chunks) == 0 {
		t.Fatal("expected chunks")
	}
	if len(chunks) > maxChunksPerFile {
		t.Fatalf("too many chunks: %d", len(chunks))
	}
}

func TestTruncateRunes(t *testing.T) {
	if TruncateRunes("abcdefghij", 4) != "abcd" {
		t.Fatal("truncate failed")
	}
}
