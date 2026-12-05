package ragdoc

import (
	"strings"
	"testing"
)

func TestIsIndexableExt(t *testing.T) {
	for _, ext := range []string{"txt", "md", "markdown", "pdf"} {
		if !IsIndexableExt(ext) {
			t.Fatalf("want indexable: %s", ext)
		}
	}
	if IsIndexableExt("png") || IsIndexableExt("exe") {
		t.Fatal("png/exe must not be text-indexable")
	}
}

func TestIsIndexableByMIME(t *testing.T) {
	if !IsIndexable("noext", "text/markdown") {
		t.Fatal("markdown MIME")
	}
	if IsIndexable("noext", "image/png") {
		t.Fatal("image MIME must not be text-indexable")
	}
	if IsIndexable("noext", "application/octet-stream") {
		t.Fatal("octet-stream alone must fail")
	}
}

func TestExtractTextPlainAndImage(t *testing.T) {
	got, err := ExtractText("a.md", "text/markdown", strings.NewReader("# 标题\n正文"), 0)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "标题") || !strings.Contains(got, "正文") {
		t.Fatalf("md extract: %q", got)
	}

	got, err = ExtractText("申报截图.png", "image/png", strings.NewReader("\x89PNG"), 0)
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Fatalf("image extract want empty, got %q", got)
	}
}
