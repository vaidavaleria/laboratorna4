package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fixedTime() time.Time {
	return time.Date(2026, 12, 16, 14, 30, 0, 0, time.FixedZone("UTC+2", 2*60*60))
}

func validDatasetJSON() []byte {
	return []byte(`{
  "schemaVersion": 1,
  "variantId": "14",
  "subject": "2025",
  "count": 5,
  "values": [165.4, 245.75, 365.2, 515.85, 245.75],
  "unit": "PLN",
  "origin": {"generator": "goldprice", "retrievedAt": "2026-12-16T14:30:00+02:00"}
}`)
}

func TestReadDatasetFixedAndStrict(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "dataset.json")
	if err := os.WriteFile(path, validDatasetJSON(), 0o666); err != nil {
		t.Fatal(err)
	}
	dataset, err := readDataset(path)
	if err != nil {
		t.Fatalf("readDataset: %v", err)
	}
	if dataset.Count != 5 || len(dataset.Values) != 5 || dataset.Subject != "2025" {
		t.Fatalf("unexpected dataset: %#v", dataset)
	}

	for name, text := range map[string]string{
		"unknown field":   `{"schemaVersion":1,"variantId":"14","subject":"2025","count":5,"values":[100,200,300,400,500],"unit":"PLN","origin":{"generator":"goldprice","retrievedAt":"2026-12-16T14:30:00+02:00"},"extra":true}`,
		"second document": string(validDatasetJSON()) + "\n{}",
		"broken json":     `{"subject":`,
		"null seed":       `{"schemaVersion":1,"variantId":"14","subject":"2025","count":5,"values":[100,200,300,400,500],"unit":"PLN","origin":{"generator":"goldprice","retrievedAt":"2026-12-16T14:30:00+02:00"},"seed":null}`,
	} {
		t.Run(name, func(t *testing.T) {
			p := filepath.Join(dir, name+".json")
			if err := os.WriteFile(p, []byte(text), 0o666); err != nil {
				t.Fatal(err)
			}
			if _, err := readDataset(p); err == nil {
				t.Fatal("expected rejection")
			}
		})
	}
}

func TestReadDatasetLimitsAndSubjectRange(t *testing.T) {
	dir := t.TempDir()
	oversize := filepath.Join(dir, "oversize.json")
	if err := os.WriteFile(oversize, bytes.Repeat([]byte(" "), maxJSONSize+1), 0o666); err != nil {
		t.Fatal(err)
	}
	if _, err := readDataset(oversize); err == nil {
		t.Fatal("expected size rejection")
	}

	dataset, _ := readDataset(filepath.Join(dir, "missing"))
	_ = dataset
	directoryErrorPath := dir
	if _, err := readDataset(directoryErrorPath); err == nil {
		t.Fatal("expected directory rejection")
	}

	dataset = Dataset{
		SchemaVersion: schemaVersion,
		VariantID:     variantID,
		Subject:       "2025",
		Count:         5,
		Values:        []float64{99.99, 200, 300, 400, 500},
		Unit:          "PLN",
		Origin:        Origin{Generator: "goldprice", RetrievedAt: "2026-12-16T14:30:00+02:00"},
	}
	if err := validateDataset(dataset); err == nil {
		t.Fatal("expected price range rejection")
	}
}

func TestWriteExclusiveAndOfflineCLI(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "new.json")
	if err := writeExclusive(path, []byte("test")); err != nil {
		t.Fatal(err)
	}
	if err := writeExclusive(path, []byte("replacement")); err == nil {
		t.Fatal("expected existing-file rejection")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "test" {
		t.Fatalf("existing bytes changed: %q", data)
	}

	input := filepath.Join(dir, "dataset.json")
	if err := os.WriteFile(input, validDatasetJSON(), 0o666); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := runAnalyze([]string{"--mode", "offline", "--input", input}, &stdout, &stderr, fixedTime)
	if code != 0 {
		t.Fatalf("offline code=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "245.75") {
		t.Fatal("offline output missing saved values")
	}
	if strings.Contains(stderr.String(), "генера") {
		t.Fatal("unexpected generator error")
	}
}

func TestAnalyzeRejectsCountBoundariesAndIncompatibleFlags(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := runAnalyze([]string{"--mode", "online", "--count", "4", "--subject", "2025"}, &stdout, &stderr, fixedTime)
	if code != 2 {
		t.Fatalf("count 4 code=%d", code)
	}

	code = runAnalyze([]string{"--mode", "online", "--count", "101", "--subject", "2025"}, &stdout, &stderr, fixedTime)
	if code != 2 {
		t.Fatalf("count 101 code=%d", code)
	}

	code = runAnalyze([]string{"--mode", "offline", "--count", "20"}, &stdout, &stderr, fixedTime)
	if code != 2 {
		t.Fatalf("offline count code=%d", code)
	}

	code = runAnalyze([]string{"--mode", "unknown"}, &stdout, &stderr, fixedTime)
	if code != 2 {
		t.Fatalf("unknown mode code=%d", code)
	}
}
