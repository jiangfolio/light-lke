package ragdoc

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

/**
 * NormalizeExtractedText 整理抽取文本：修复 PDF「一字一行」竖排，折叠空白。
 */
func NormalizeExtractedText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}

	// 1. 按行统计短行占比（≤8 字），识别碎行/一字一行 PDF
	lines := strings.Split(s, "\n")
	nonEmpty, short := 0, 0
	for _, ln := range lines {
		t := strings.TrimSpace(ln)
		if t == "" {
			continue
		}
		nonEmpty++
		if utf8.RuneCountInString(t) <= 8 {
			short++
		}
	}

	// 2. 碎行占多数时直接拼接，避免向量与展示竖排刷屏
	if nonEmpty >= 5 && float64(short)/float64(nonEmpty) >= 0.45 {
		var b strings.Builder
		b.Grow(len(s))
		for _, ln := range lines {
			t := strings.TrimSpace(ln)
			if t == "" {
				continue
			}
			b.WriteString(t)
		}
		return collapseSpaces(b.String())
	}

	// 3. 正常文本：多空行压成段落，行内空白折叠
	var paras []string
	var cur []string
	flush := func() {
		if len(cur) == 0 {
			return
		}
		paras = append(paras, strings.Join(cur, ""))
		cur = cur[:0]
	}
	for _, ln := range lines {
		t := strings.TrimSpace(ln)
		if t == "" {
			flush()
			continue
		}
		// 纯英文行之间补空格；CJK 相邻不插空格
		if len(cur) > 0 && needsSpaceBetween(cur[len(cur)-1], t) {
			cur = append(cur, " ", t)
		} else {
			cur = append(cur, t)
		}
	}
	flush()
	return strings.TrimSpace(strings.Join(paras, "\n"))
}

func needsSpaceBetween(prev, next string) bool {
	pr, _ := utf8.DecodeLastRuneInString(prev)
	nr, _ := utf8.DecodeRuneInString(next)
	if pr == utf8.RuneError || nr == utf8.RuneError {
		return false
	}
	return isLatin(pr) && isLatin(nr)
}

func isLatin(r rune) bool {
	return (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
}

func collapseSpaces(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	prevSpace := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			if prevSpace {
				continue
			}
			b.WriteRune(' ')
			prevSpace = true
			continue
		}
		prevSpace = false
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}
