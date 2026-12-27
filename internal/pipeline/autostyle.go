package pipeline

import (
	"github.com/askrejans/crowdoc/v2/ast"
	"github.com/askrejans/crowdoc/v2/internal/support/doctype"
)

// styleForType picks a style from the declared document type, the title,
// or the input format.
func styleForType(docType, title string, f Format) string {
	for _, s := range []string{docType, title} {
		if kind := doctype.Classify(s); kind != "" {
			return kind
		}
	}
	switch f {
	case FormatCSV, FormatTSV, FormatXLSX, FormatODS:
		return "data"
	case FormatText:
		return "minimal"
	case FormatNotebook:
		return "notes"
	case FormatEPUB:
		return "book"
	}
	return "report"
}

// styleTitle is the title the style is judged by. The style is chosen before
// normalisation promotes an opening heading to the title, so look at that
// heading here. Headings of spreadsheets are sheet names, which say nothing
// about how to set the document.
func styleTitle(doc *ast.Document, f Format) string {
	if doc.Meta.Title != "" {
		return doc.Meta.Title
	}
	switch f {
	case FormatCSV, FormatTSV, FormatXLSX, FormatODS:
		return ""
	}
	for _, b := range doc.Blocks {
		switch n := b.(type) {
		case *ast.Heading:
			return ast.PlainText(n.Inlines)
		case *ast.Para:
			if len(ast.TrimInlines(n.Inlines)) == 0 {
				continue
			}
		}
		return ""
	}
	return ""
}
