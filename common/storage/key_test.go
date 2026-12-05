package storage

import "testing"

func TestSanitizeOriginalNameKeepsExtForCJKBase(t *testing.T) {
	got, err := SanitizeOriginalName("附件1.面上项目申报指南.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if got != "1.pdf" && got[len(got)-4:] != ".pdf" {
		t.Fatalf("want *.pdf, got %q", got)
	}
	// 纯中文 basename 也应保留扩展名，不能被 Trim 成无点号的 pdf
	got2, err := SanitizeOriginalName("申报指南.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if got2 != "file.pdf" {
		t.Fatalf("want file.pdf, got %q", got2)
	}
}

func TestNormalizeKey(t *testing.T) {
	ok := []string{"a", "a/b", "tenant/obj/uuid-1", "A.B_c-1"}
	for _, k := range ok {
		got, err := NormalizeKey(k)
		if err != nil || got != k {
			t.Fatalf("NormalizeKey(%q)=%q,%v", k, got, err)
		}
	}
	bad := []string{
		"",
		"/abs",
		"..",
		"a/../b",
		"a//b",
		`a\b`,
		"C:/x",
		"a/./b",
		string([]byte{'a', 0x01, 'b'}),
	}
	for _, k := range bad {
		if _, err := NormalizeKey(k); err == nil {
			t.Fatalf("NormalizeKey(%q) want error", k)
		}
	}
	long := make([]byte, MaxKeyLen+1)
	for i := range long {
		long[i] = 'a'
	}
	if _, err := NormalizeKey(string(long)); err == nil {
		t.Fatal("expected too long key error")
	}
}
