package ragdoc

import "testing"

func TestNormalizeExtractedText_VerticalPDF(t *testing.T) {
	in := "一\n次\n性\n补\n正\n资\n料\n操\n作\n手\n册\n"
	out := NormalizeExtractedText(in)
	if out != "一次性补正资料操作手册" {
		t.Fatalf("got %q", out)
	}
}

func TestNormalizeExtractedText_BrokenPhrases(t *testing.T) {
	in := "1\n附件\n1\n202\n7\n年度贵州省\n基础研究计划\n面上项目\n申报指南\n"
	out := NormalizeExtractedText(in)
	want := "1附件12027年度贵州省基础研究计划面上项目申报指南"
	if out != want {
		t.Fatalf("got %q want %q", out, want)
	}
}

func TestNormalizeExtractedText_NormalParagraphs(t *testing.T) {
	in := "第一段内容。\n\n第二段内容。"
	out := NormalizeExtractedText(in)
	if out != "第一段内容。\n第二段内容。" {
		t.Fatalf("got %q", out)
	}
}
