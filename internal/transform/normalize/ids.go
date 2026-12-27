package normalize

import (
	"net/url"
	"strconv"
	"strings"
	"unicode"

	"github.com/askrejans/crowdoc/v2/ast"
)

// ensureIDs makes identifiers unique and usable as labels, and points the
// cross-references and internal links written for the original spelling at
// the result. The first element keeps a repeated identifier.
func ensureIDs(doc *ast.Document) {
	used := map[string]bool{}
	next := map[string]int{}
	final := map[string]string{} // identifier as written -> as used
	claim := func(id *string, clean string) {
		if clean == "" {
			*id = ""
			return
		}
		written, got := *id, clean
		for n := max(next[clean], 1) + 1; used[got]; n++ {
			got = clean + "-" + strconv.Itoa(n)
			next[clean] = n
		}
		used[got] = true
		*id = got
		if _, ok := final[written]; !ok {
			final[written] = got
		}
	}
	each := func(b ast.Block) bool {
		switch n := b.(type) {
		case *ast.Heading:
			claim(&n.Attr.ID, SanitizeID(n.Attr.ID))
		case *ast.Figure:
			claim(&n.Attr.ID, SanitizeID(n.Attr.ID))
		case *ast.Table:
			claim(&n.Attr.ID, SanitizeID(n.Attr.ID))
		case *ast.CodeBlock:
			claim(&n.Attr.ID, n.Attr.ID)
		case *ast.Div:
			claim(&n.Attr.ID, n.Attr.ID)
		case *ast.MathBlock:
			claim(&n.Label, n.Label)
		}
		return true
	}
	ast.WalkBlocks(doc.Meta.Abstract, each)
	ast.WalkBlocks(doc.Blocks, each)

	retarget := func(in ast.Inline) {
		switch n := in.(type) {
		case *ast.Ref:
			if to, ok := final[n.Target]; ok {
				n.Target = to
			}
		case *ast.Link:
			frag, ok := strings.CutPrefix(strings.TrimSpace(n.URL), "#")
			if !ok {
				return
			}
			if to, ok := final[frag]; ok {
				n.URL = "#" + to
				return
			}
			// Browsers and editors percent-encode other scripts.
			if dec, err := url.PathUnescape(frag); err == nil && dec != frag {
				if to, ok := final[dec]; ok {
					n.URL = "#" + to
				}
			}
		}
	}
	ast.WalkInlines(doc.Meta.Abstract, retarget)
	ast.WalkInlines(doc.Blocks, retarget)
}

// SanitizeID keeps letters, digits and "-_:." so identifiers are valid
// labels in every output format.
func SanitizeID(s string) string {
	var sb strings.Builder
	for _, r := range strings.TrimSpace(s) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) || r == '-' || r == '_' || r == ':' || r == '.':
			sb.WriteRune(r)
		case unicode.IsSpace(r):
			sb.WriteByte('-')
		}
	}
	out := strings.Trim(sb.String(), "-.:")
	if out != "" && !unicode.IsLetter([]rune(out)[0]) {
		out = "id-" + out
	}
	return out
}
