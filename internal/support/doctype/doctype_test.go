package doctype

import (
	"testing"

	"golang.org/x/text/unicode/norm"
)

func TestClassify(t *testing.T) {
	for text, want := range map[string]string{
		"Invoice 42":                  "invoice",
		"Rēķins Nr. 5":                "invoice",
		"счёт 5":                      "invoice",
		"Arve 2026/17":                "invoice",
		"Kaufvertrag":                 "legal",
		"Umowa najmu":                 "legal",
		"Terms of  Service":           "legal",
		"Līgums":                      "ligums",
		"Pakalpojumu līguma projekts": "ligums",
		"Résumé":                      "cv",
		"My résumé (2026)":            "cv",
		"Jahresbericht":               "report",
		"Sitzungsprotokoll":           "minutes",
		"Protokols Nr. 3":             "minutes",
		"HTTP protocol specification": "technical",
		"Notice of meeting":           "memo",
		"Student handbook":            "manual",
		// Keywords inside unrelated words.
		"Harvest 2026":             "",
		"Marvel movies":            "",
		"Contraction of muscles":   "",
		"Subcontractor list":       "",
		"Cartagena travel guide":   "",
		"Particle physics":         "",
		"Course catalogue":         "",
		"Journalism today":         "",
		"Noticeable changes":       "",
		"Manually operated valves": "",
		"Berechnung der Statik":    "",
		"Harvest report 2026":      "report",
		"":                         "",
	} {
		if got := Classify(text); got != want {
			t.Errorf("Classify(%q) = %q, want %q", text, got, want)
		}
		if got := Classify(norm.NFD.String(text)); got != want {
			t.Errorf("Classify(decomposed %q) = %q, want %q", text, got, want)
		}
	}
	if !IsAgreement("Nomas līgums") || !IsAgreement("Service Agreement") || IsAgreement("Subcontractor list") {
		t.Error("IsAgreement misjudges contracts")
	}
}
