package crowdoc

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
)

func inspectText(t *testing.T, name, text string) *Outline {
	t.Helper()
	o, err := Inspect(context.Background(), Source{Name: name, Data: []byte(text)}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func TestStyleFollowsOpeningHeading(t *testing.T) {
	for text, want := range map[string]string{
		"# Invoice 42\n\nText\n":           "invoice",
		"# Harvest report\n\nText\n":       "report",
		"Text first.\n\n# Invoice terms\n": "report",
	} {
		if got := inspectText(t, "a.md", text).Style; got != want {
			t.Errorf("style of %q = %s, want %s", text, got, want)
		}
	}
	if got := inspectText(t, "a.csv", "Invoice,Total\n1,2\n").Style; got != "data" {
		t.Errorf("style of a CSV file = %s", got)
	}
}

func TestCounts(t *testing.T) {
	c := inspectText(t, "a.md", "# T\n\n日本語の文章\n\n::: {.center}\nMiddle\n:::\n\n::: note\nBoxed\n:::\n").Counts
	if c.Words != 8 || c.Callouts != 1 {
		t.Errorf("counts = %+v, want 8 words and 1 callout", c)
	}
}

func TestInputErrorsAreMatchable(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		src  Source
		want error
	}{
		"empty":  {Source{}, ErrNoInput},
		"xls":    {Source{Name: "old.xls", Data: []byte("\xD0\xCF\x11\xE0")}, ErrUnsupportedFormat},
		"binary": {Source{Name: "x.bin", Data: []byte{0, 1, 2, 3, 0, 0xFF}}, ErrUnsupportedFormat},
		"format": {Source{Name: "x", Data: []byte("x"), Format: "wat"}, ErrUnsupportedFormat},
	} {
		if _, err := Inspect(ctx, tc.src, Options{}); !errors.Is(err, tc.want) {
			t.Errorf("%s: got %v, want %v", name, err, tc.want)
		}
	}
}

func TestFormattedReferencesEscapeMarkdown(t *testing.T) {
	bib := []byte(`@article{a,author={Smith, Ann},title={Learning C* [draft]},journal={J},year=2020}`)
	r, err := FormatReferences(map[string][]byte{"a.bib": bib}, nil, "apa", "en")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.Markdown[0], `C\* \[draft\]`) || !strings.Contains(r.Text[0], "C* [draft]") {
		t.Errorf("markdown %q, text %q", r.Markdown[0], r.Text[0])
	}
}

// Repeated and unusual identifiers used to make Typst reject the project.
func TestIdentifiersCompile(t *testing.T) {
	if os.Getenv("CROWDOC_TYPST") == "" {
		t.Skip("CROWDOC_TYPST not set")
	}
	for _, text := range []string{
		"# T\n\n```go {#lst:x}\na\n```\n\n```go {#lst:x}\nb\n```\n\nSee @lst:x.\n",
		"# T\n\n$$a=b$$ {#eq:1}\n\n$$c=d$$ {#eq:1}\n\nSee @eq:1.\n",
		"# T\n\n$$a=b \\label{eq:1}$$\n\n$$c=d \\label{eq:1}$$\n\nSee @eq:1.\n",
		"# T\n\n::: {.note #n}\nA\n:::\n\n::: {.note #n}\nB\n:::\n\n[x](#n)\n",
		"---\ntitle: x\n---\n\n# 1 Intro {#1-intro}\n\n[link](#1-intro), [@1-intro]\n\n# Two\n",
		"# T\n\n## Ābols un bumbieris\n\n[x](#%C4%81bols-un-bumbieris) [y](#ābols-un-bumbieris)\n\n## Привет мир\n\n[z](#привет-мир)\n",
	} {
		res, err := Convert(context.Background(), Source{Name: "a.md", Data: []byte(text)}, Options{})
		if err != nil {
			t.Errorf("%q: %v", text, err)
			continue
		}
		for _, w := range res.Warnings {
			if strings.Contains(w, "unresolved") {
				t.Errorf("%q: %s", text, w)
			}
		}
		main := string(res.Bundle.Files["main.typ"])
		if links := strings.Count(text, "](#"); strings.Count(main, "#link(<") != links {
			t.Errorf("%q: want %d internal links in\n%s", text, links, main[strings.LastIndex(main, ")\n\n"):])
		}
	}
}
