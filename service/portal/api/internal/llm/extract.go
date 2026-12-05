package llm

import (
	"io"

	"github.com/jiangbyte/light-gozero/common/ragdoc"
)

// ExtractText 见 ragdoc.ExtractText。
func ExtractText(filename, contentType string, r io.Reader, maxBytes int64) (string, error) {
	return ragdoc.ExtractText(filename, contentType, r, maxBytes)
}

// IsIndexableExt 见 ragdoc.IsIndexableExt。
func IsIndexableExt(ext string) bool { return ragdoc.IsIndexableExt(ext) }

// IsImageExt 见 ragdoc.IsImageExt。
func IsImageExt(ext string) bool { return ragdoc.IsImageExt(ext) }
