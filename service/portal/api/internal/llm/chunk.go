package llm

import "github.com/jiangbyte/light-gozero/common/ragdoc"

// ChunkText 见 ragdoc.ChunkText。
func ChunkText(text string) []string { return ragdoc.ChunkText(text) }

// TruncateRunes 见 ragdoc.TruncateRunes。
func TruncateRunes(s string, max int) string { return ragdoc.TruncateRunes(s, max) }
