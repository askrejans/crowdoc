package ast

import "testing"

func TestCountWords(t *testing.T) {
	for s, want := range map[string]int{
		"":                       0,
		"  one\u00a0two\tthree ": 3,
		"well-known":             1,
		"日本語の文章です。":              8,
		"用 Go 写的程序":              6,
		"한국어 문장입니다":              2,
	} {
		if got := CountWords(s); got != want {
			t.Errorf("CountWords(%q) = %d, want %d", s, got, want)
		}
	}
}
