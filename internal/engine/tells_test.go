package engine

import (
	"time"

	"innobytes.tech/bflow/internal/guard"
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/review"
)

func TestReviewIncompleteQuestionTells(t *testing.T) {
	m := review.Map{HasDocs: true, QuestionTells: []string{"Lo acepta (actual)"}}
	rej := reviewIncomplete(review.Coverage{}, m, true, "", false)
	if rej == nil || rej.Code != "review_incomplete" || !strings.Contains(rej.Reason, "- Lo acepta (actual)") ||
		!strings.Contains(rej.Reason, "Preguntas de producto") {
		t.Fatalf("rechazo: %+v", rej)
	}
	m.QuestionTells = nil
	if rej := reviewIncomplete(review.Coverage{}, m, true, "", false); rej != nil {
		t.Errorf("sin marcas no debe rechazar: %+v", rej)
	}
}

func TestReviewIncompleteRedNoExits(t *testing.T) {
	m := review.Map{HasDocs: true, RedNoExits: []string{"`a.go`: cambia el estado"}}
	rej := reviewIncomplete(review.Coverage{}, m, true, "", false)
	if rej == nil || rej.Code != "review_incomplete" || !strings.Contains(rej.Reason, "- `a.go`: cambia el estado") ||
		!strings.Contains(rej.Reason, "caminos") {
		t.Fatalf("rechazo: %+v", rej)
	}
	m.RedNoExits = nil
	if rej := reviewIncomplete(review.Coverage{}, m, true, "", false); rej != nil {
		t.Errorf("con caminos no debe rechazar: %+v", rej)
	}
}

func TestReviewIncompleteUnreadLogic(t *testing.T) {
	diff := []string{"internal/config/shared.go", "internal/cli/profile_import.go", "internal/cli/profile_import_test.go", "docs/guia.md", "internal/ok.go"}
	isTest := func(p string) bool { return strings.HasSuffix(p, "_test.go") }
	reads := []review.Read{{TS: time.Now(), Tool: guard.Read, Paths: []string{"internal/ok.go"}, ReadHook: true}}
	cov := review.Measure(diff, 300, reads, nil, isTest, nil)
	m := review.Map{HasDocs: true}
	rej := reviewIncomplete(cov, m, true, "", false)
	if rej == nil || rej.Code != "review_incomplete" ||
		!strings.Contains(rej.Reason, "internal/config/shared.go") || !strings.Contains(rej.Reason, "internal/cli/profile_import.go") {
		t.Fatalf("debe nombrar la lógica sin leer: %+v", rej)
	}
	if strings.Contains(rej.Reason, "_test.go") || strings.Contains(rej.Reason, "guia.md") {
		t.Errorf("pruebas y docs sin leer no bloquean: %s", rej.Reason)
	}
	reads = append(reads, review.Read{TS: time.Now(), Tool: guard.Read, Paths: []string{"internal/config/shared.go", "internal/cli/profile_import.go"}, ReadHook: true})
	cov = review.Measure(diff, 300, reads, nil, isTest, nil)
	if rej := reviewIncomplete(cov, m, true, "", false); rej != nil {
		t.Errorf("con la lógica leída no debe rechazar: %+v", rej)
	}
}

func TestReviewIncompleteDocsPatterns(t *testing.T) {
	m := review.Map{HasDocs: true, Docs: []string{"docs/*/guia|guide.md", "docs/es/comandos.md"}}
	rej := reviewIncomplete(review.Coverage{}, m, true, "", false)
	if rej == nil || rej.Code != "review_incomplete" || !strings.Contains(rej.Reason, "docs/*/guia|guide.md") ||
		strings.Contains(rej.Reason, "- docs/es/comandos.md") {
		t.Fatalf("debe rechazar solo el patrón: %+v", rej)
	}
	m.Docs = []string{"docs/es/comandos.md"}
	if rej := reviewIncomplete(review.Coverage{}, m, true, "", false); rej != nil {
		t.Errorf("rutas literales no rechazan: %+v", rej)
	}
}
