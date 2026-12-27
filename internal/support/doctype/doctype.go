// Package doctype recognises what kind of document a title or a declared
// type describes, in the languages people most often name documents in.
package doctype

import (
	"regexp"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// Kinds with a meaning beyond the style of the same name.
const (
	// Ligums is an agreement written in Latvian.
	Ligums = "ligums"
	// Legal is any other agreement or contract.
	Legal = "legal"
)

// rules map keywords to kinds, in priority order; kinds are style names.
//
// Terms match whole words regardless of case. A "*" stands for any further
// letters, for languages that inflect ("līgum*") or build compounds
// ("*vertrag"). Keep plain terms free of it: "arve" is an Estonian invoice,
// "harvest" is not.
var rules = []struct {
	kind string
	re   *regexp.Regexp
}{
	{Ligums, terms("*līgum*", "ligums", "ligumi", "vienošan*")},
	{Legal, terms("agreement", "agreements", "contract", "contracts", "nda", "*vertrag", "*verträge", "contrat", "contrats",
		"contrato", "contratos", "contratto", "contratti", "umowa", "umowy", "smlouva", "smlouvy", "sutartis", "sutartys",
		"*leping", "*sopimus", "*avtal", "*aftale", "*overeenkomst", "*szerződés", "*sözleşme*", "договор*", "угода",
		"terms of service", "terms of use", "terms and conditions", "terms and service", "terms and use")},
	{"invoice", terms("invoice", "invoices", "rēķin*", "rekins", "rekini", "bill", "receipt", "receipts", "rechnung", "rechnungen",
		"facture", "factures", "factura", "facturas", "fattura", "fatture", "faktura", "faktury", "sąskait*", "arve", "lasku",
		"счёт", "счет", "quotation", "quotations", "credit note", "credit notes")},
	{"memo", terms("memo", "memos", "memorandum", "memorands", "notice", "notices", "announcement", "announcements", "rundschreiben")},
	{"minutes", terms("minutes", "protokols", "protokoli", "*protokoll", "procès-verbal", "acta de", "verbale")},
	{"letter", terms("letter", "vēstul*", "correspondence", "brief an", "lettre", "carta")},
	{"thesis", terms("thesis", "theses", "dissertation", "dissertations", "diplomdarb*", "bakalaura darb*", "maģistra darb*",
		"promocijas darb*", "doktorarbeit", "masterarbeit", "bachelorarbeit", "mémoire", "tesis", "tesi")},
	{"cv", terms("cv", "résumé", "resume", "curriculum vitae", "dzīvesgājum*", "lebenslauf")},
	{"proposal", terms("proposal", "proposals", "piedāvājum*", "angebot", "angebote", "proposition", "propuesta", "proposta", "statement of work")},
	{"whitepaper", terms("white paper", "white papers", "whitepaper", "whitepapers")},
	{"policy", terms("policy", "policies", "procedure", "procedures", "politika", "kārtība", "noteikumi", "*richtlinie", "*richtlinien", "politique", "política")},
	{"manual", terms("manual", "manuals", "handbook", "handbooks", "user guide", "rokasgrāmat*", "lietošanas instrukcij*", "*handbuch", "bedienungsanleitung")},
	{"newsletter", terms("newsletter", "newsletters", "bulletin", "bulletins", "jaunumi")},
	{"notes", terms("lecture", "lectures", "lekcij*", "study notes", "*vorlesung", "cours")},
	{"article", terms("paper", "papers", "research", "study", "studies", "journal", "article", "articles", "pētījum*", "raksts", "raksti", "*studie", "étude", "estudio")},
	{"technical", terms("spec", "specs", "specification", "specifications", "technical", "api", "apis", "architecture", "tehniskā", "technische", "protocol", "protocols")},
	{"slides", terms("slides", "presentation", "presentations", "prezentācij*", "präsentation")},
	{"report", terms("report", "reports", "analysis", "review", "reviews", "pārskat*", "ziņojum*", "*bericht", "rapport", "informe", "relazione")},
}

// terms compiles a word list. RE2's \b only knows ASCII letters, so word
// edges are spelled out: "résumé" ends in a letter it would not recognise.
func terms(list ...string) *regexp.Regexp {
	alts := make([]string, len(list))
	for i, t := range list {
		q := regexp.QuoteMeta(t)
		q = strings.ReplaceAll(q, `\*`, `\p{L}*`)
		alts[i] = strings.ReplaceAll(q, " ", `\s+`)
	}
	return regexp.MustCompile(`(?i)(?:^|[^\p{L}\p{N}])(?:` + strings.Join(alts, "|") + `)(?:$|[^\p{L}\p{N}])`)
}

// Classify returns the kind of document text names, or "".
func Classify(text string) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}
	text = norm.NFC.String(text) // macOS file names are decomposed
	for _, r := range rules {
		if r.re.MatchString(text) {
			return r.kind
		}
	}
	return ""
}

// IsAgreement reports whether text names a contract, which is signed.
func IsAgreement(text string) bool {
	k := Classify(text)
	return k == Legal || k == Ligums
}
