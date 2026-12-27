package normalize

import (
	"testing"

	"github.com/askrejans/crowdoc/v2/ast"
)

func TestIdentifiersStayReachable(t *testing.T) {
	ref := &ast.Ref{Target: "1-intro"}
	link := &ast.Link{URL: "#%C4%81boli", Inlines: ast.Str("apples")}
	twice := &ast.Ref{Target: "lst:x"}
	first := &ast.CodeBlock{Attr: ast.Attr{ID: "lst:x"}}
	second := &ast.CodeBlock{Attr: ast.Attr{ID: "lst:x"}}
	eq1, eq2 := &ast.MathBlock{Label: "eq:1"}, &ast.MathBlock{Label: "eq:1"}
	h := &ast.Heading{Level: 1, Inlines: ast.Str("1 Intro"), Attr: ast.Attr{ID: "1-intro"}}
	doc := &ast.Document{Blocks: []ast.Block{
		h, &ast.Heading{Level: 1, Inlines: ast.Str("Āboli"), Attr: ast.Attr{ID: "āboli"}},
		first, second, eq1, eq2,
		&ast.Div{Attr: ast.Attr{ID: "1-intro", Classes: []string{"note"}}},
		&ast.Para{Inlines: []ast.Inline{ref, link, twice}},
	}}
	ensureIDs(doc)
	if h.Attr.ID != "id-1-intro" || ref.Target != h.Attr.ID {
		t.Errorf("reference %q does not follow heading %q", ref.Target, h.Attr.ID)
	}
	if link.URL != "#āboli" {
		t.Errorf("percent-encoded link = %q", link.URL)
	}
	if first.Attr.ID != "lst:x" || second.Attr.ID == "lst:x" || twice.Target != "lst:x" {
		t.Errorf("repeated listing ids: %q, %q, reference %q", first.Attr.ID, second.Attr.ID, twice.Target)
	}
	if eq1.Label == eq2.Label {
		t.Errorf("repeated equation label %q", eq1.Label)
	}
}
