package ragdoc

import (
	"strings"
	"unicode/utf8"
)

const (
	defaultChunkSize    = 800
	defaultChunkOverlap = 100
	maxChunksPerFile    = 40
	MaxTextChars        = 200_000
	MaxPlainReadBytes   = 256 << 10 // 256KiB 纯文本读入上限
)

// ChunkText 按字符窗口切分，带重叠；超限截断。
func ChunkText(text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	runes := []rune(text)
	if len(runes) > MaxTextChars {
		runes = runes[:MaxTextChars]
	}
	size := defaultChunkSize
	overlap := defaultChunkOverlap
	if overlap >= size {
		overlap = size / 4
	}
	var out []string
	for start := 0; start < len(runes) && len(out) < maxChunksPerFile; {
		end := start + size
		if end > len(runes) {
			end = len(runes)
		}
		piece := strings.TrimSpace(string(runes[start:end]))
		if piece != "" {
			out = append(out, piece)
		}
		if end >= len(runes) {
			break
		}
		start = end - overlap
		if start < 0 {
			start = 0
		}
		if start >= end {
			start = end
		}
	}
	return out
}

// TruncateRunes 截断到 max 个 rune。
func TruncateRunes(s string, max int) string {
	if max <= 0 || utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max])
}
