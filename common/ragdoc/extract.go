package ragdoc

import (
	"bytes"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/ledongthuc/pdf"
)

// ExtractText 从对象内容抽取可索引文本；图片无 OCR，返回空（由上层决定是否跳过向量化）。
func ExtractText(filename, contentType string, r io.Reader, maxBytes int64) (string, error) {
	if maxBytes <= 0 {
		maxBytes = MaxPlainReadBytes
	}
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(filename), "."))
	ct := strings.ToLower(contentType)

	switch {
	case isImage(ext, ct):
		_, _ = io.Copy(io.Discard, io.LimitReader(r, 1<<20))
		return "", nil
	case ext == "pdf" || strings.Contains(ct, "pdf"):
		data, err := io.ReadAll(io.LimitReader(r, 16<<20))
		if err != nil {
			return "", err
		}
		raw, err := extractPDF(data)
		if err != nil {
			return "", err
		}
		return NormalizeExtractedText(raw), nil
	case ext == "txt" || ext == "md" || ext == "markdown" ||
		strings.HasPrefix(ct, "text/") ||
		strings.Contains(ct, "markdown"):
		data, err := io.ReadAll(io.LimitReader(r, maxBytes))
		if err != nil {
			return "", err
		}
		if !utf8.Valid(data) {
			return "", fmt.Errorf("非 UTF-8 文本")
		}
		return NormalizeExtractedText(string(data)), nil
	default:
		return "", fmt.Errorf("不支持索引的类型")
	}
}

func isImage(ext, ct string) bool {
	switch ext {
	case "jpg", "jpeg", "png", "gif", "webp", "bmp":
		return true
	}
	return strings.HasPrefix(ct, "image/")
}

func extractPDF(data []byte) (string, error) {
	reader, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", err
	}
	var b strings.Builder
	total := reader.NumPage()
	for i := 1; i <= total; i++ {
		page := reader.Page(i)
		if page.V.IsNull() {
			continue
		}
		text, err := page.GetPlainText(nil)
		if err != nil {
			continue
		}
		b.WriteString(text)
		b.WriteByte('\n')
		if b.Len() > MaxTextChars*4 {
			break
		}
	}
	out := strings.TrimSpace(b.String())
	if out == "" {
		return "", fmt.Errorf("未能抽取 PDF 文本")
	}
	return out, nil
}

// IsIndexableExt 是否可文本向量化（图片走对话视觉，不入此列）。
func IsIndexableExt(ext string) bool {
	switch strings.ToLower(ext) {
	case "txt", "md", "markdown", "pdf":
		return true
	default:
		return false
	}
}

// IsIndexable 按文件名扩展名或 Content-Type 判断是否可文本向量化。
func IsIndexable(filename, contentType string) bool {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(filename), "."))
	if IsIndexableExt(ext) {
		return true
	}
	ct := strings.ToLower(strings.TrimSpace(contentType))
	if strings.Contains(ct, "pdf") {
		return true
	}
	if strings.HasPrefix(ct, "text/") || strings.Contains(ct, "markdown") {
		return true
	}
	return false
}

// IsImageExt 是否图片。
func IsImageExt(ext string) bool {
	switch strings.ToLower(ext) {
	case "jpg", "jpeg", "png", "gif", "webp", "bmp":
		return true
	default:
		return false
	}
}
