package report

import (
	"bytes"
	"strings"
	"testing"

	"lab2_variant14_gold/analyzer"
)

func TestRenderEscapesSubjectAndContainsContent(t *testing.T) {
	view := View{
		Title:         "Звіт",
		VariantNumber: "14",
		VariantName:   "Ціна",
		Subject:       `<script>document.title='НЕБЕЗПЕЧНО'</script>`,
		Unit:          "PLN",
		Origin:        "goldprice",
		RunMode:       "offline",
		RetrievedAt:   "2026-12-16T14:30:00+02:00",
		CreatedAt:     "2026-12-16T12:30:00Z",
		Values:        []ValueRow{{Position: 1, Value: 245.75}, {Position: 2, Value: 245.75}},
		Statistics:    analyzer.Statistics{Count: 2, Sum: 491.50, Min: 245.75, Max: 245.75, Average: 245.75},
		Categories: []analyzer.Category{
			{Name: "Низька", Count: 0},
			{Name: "Помірна", Count: 2},
		},
		Repeats: []analyzer.Repeat{{Price: 245.75, Frequency: 2}},
	}
	var buf bytes.Buffer
	if err := RenderTo(&buf, view); err != nil {
		t.Fatal(err)
	}
	html := buf.String()
	if !strings.Contains(html, "&lt;script&gt;") || !strings.Contains(html, "&lt;/script&gt;") {
		t.Fatal("untrusted subject was not escaped")
	}
	if strings.Contains(html, "<script") || strings.Contains(html, "<b>Тест") {
		t.Fatal("subject created markup")
	}
	if !strings.Contains(html, "Повтори") || !strings.Contains(html, "245.75") {
		t.Fatal("report missing required content")
	}
}

func TestRenderNoRepeatsAndZeroCategory(t *testing.T) {
	view := View{
		Title:         "Звіт",
		VariantNumber: "14",
		VariantName:   "Ціна",
		Subject:       "2025",
		Unit:          "PLN",
		Origin:        "goldprice",
		RunMode:       "online",
		RetrievedAt:   "2026-12-16T14:30:00+02:00",
		CreatedAt:     "2026-12-16T12:30:00Z",
		Values:        []ValueRow{{Position: 1, Value: 100}},
		Statistics:    analyzer.Statistics{Count: 1, Sum: 100, Min: 100, Max: 100, Average: 100},
		Categories:    []analyzer.Category{{Name: "Нульова", Count: 0}},
	}
	htmlBytes, err := Render(view)
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlBytes)
	if !strings.Contains(html, "Повторів немає.") || !strings.Contains(html, "Нульова") {
		t.Fatal("report missing no-repeat or zero-category content")
	}
}
