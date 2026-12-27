package ast

import "unicode"

// CountWords counts the words of s the way word processors do: runs of
// non-space characters, with every Chinese or Japanese character counting as
// one word, because those scripts do not separate words with spaces.
func CountWords(s string) int {
	n, in := 0, false
	for _, r := range s {
		switch {
		case unicode.IsSpace(r):
			in = false
		case unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana):
			n++
			in = false
		case r >= 0x3000 && r <= 0x303F || r >= 0xFF00 && r <= 0xFF0F: // CJK punctuation
			in = false
		case !in:
			n++
			in = true
		}
	}
	return n
}
