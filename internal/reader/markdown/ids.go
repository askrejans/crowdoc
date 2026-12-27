package markdown

import (
	"strconv"
	"strings"
	"unicode"

	gast "github.com/yuin/goldmark/ast"
	"golang.org/x/text/unicode/norm"
)

// headingIDs derives heading identifiers the way GitHub does: lower-case,
// spaces to hyphens, punctuation dropped, letters of every script kept.
// goldmark's own generator keeps ASCII only, which turned "Ābols" into
// "bols" and every Cyrillic or CJK heading into "heading-1", so links written
// for them had no target. ASCII headings get the same identifiers as before.
type headingIDs struct {
	used map[string]bool
	next map[string]int // last suffix tried per base
}

func newHeadingIDs() *headingIDs {
	return &headingIDs{used: map[string]bool{}, next: map[string]int{}}
}

// Generate implements parser.IDs.
func (h *headingIDs) Generate(value []byte, kind gast.NodeKind) []byte {
	var sb strings.Builder
	for _, r := range norm.NFC.String(strings.TrimSpace(string(value))) {
		switch {
		case r == '-' || r == '_' || r < 0x80 && unicode.IsSpace(r):
			sb.WriteByte('-')
		case unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r):
			sb.WriteRune(unicode.ToLower(r))
		}
	}
	base := sb.String()
	if base == "" {
		base = "id"
		if kind == gast.KindHeading {
			base = "heading"
		}
	}
	id := base
	for n := h.next[base] + 1; h.used[id]; n++ {
		id = base + "-" + strconv.Itoa(n)
		h.next[base] = n
	}
	h.used[id] = true
	return []byte(id)
}

// Put implements parser.IDs.
func (h *headingIDs) Put(value []byte) { h.used[string(value)] = true }
