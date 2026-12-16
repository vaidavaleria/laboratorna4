package report

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io"

	"lab2_variant14_gold/analyzer"
)

//go:embed templates/report.html
var templateFiles embed.FS

type ValueRow struct {
	Position int
	Value    float64
}

type View struct {
	Title         string
	VariantNumber string
	VariantName   string
	Subject       string
	Unit          string
	Origin        string
	RunMode       string
	RetrievedAt   string
	CreatedAt     string
	Seed          string
	Values        []ValueRow
	Statistics    analyzer.Statistics
	Categories    []analyzer.Category
	Repeats       []analyzer.Repeat
}

func Render(view View) ([]byte, error) {
	tmpl, err := template.ParseFS(templateFiles, "templates/report.html")
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, view); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func RenderTo(w io.Writer, view View) error {
	tmpl, err := template.ParseFS(templateFiles, "templates/report.html")
	if err != nil {
		return fmt.Errorf("неможливо розібрати шаблон: %w", err)
	}
	if err := tmpl.Execute(w, view); err != nil {
		return fmt.Errorf("неможливо сформувати HTML: %w", err)
	}
	return nil
}
