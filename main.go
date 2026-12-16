package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/goldprice"
	"lab2_variant14_gold/analyzer"
	"lab2_variant14_gold/report"
)

const (
	programName   = "gold-price-analyzer"
	version       = "1.0.0"
	maxSubject    = 100
	schemaVersion = 1
	variantID     = "14"
	maxJSONSize   = 1024 * 1024
)

type Origin struct {
	Generator   string `json:"generator"`
	RetrievedAt string `json:"retrievedAt"`
}

type Dataset struct {
	SchemaVersion int       `json:"schemaVersion"`
	VariantID     string    `json:"variantId"`
	Subject       string    `json:"subject"`
	Count         int       `json:"count"`
	Values        []float64 `json:"values"`
	Unit          string    `json:"unit"`
	Origin        Origin    `json:"origin"`
	Seed          *int64    `json:"seed,omitempty"`
}

func main() {
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Помилка: потрібна підкоманда analyze, help або version")
		fmt.Fprintln(os.Stderr, "Спробуйте: go run . -- help")
		os.Exit(2)
	}

	switch args[0] {
	case "analyze":
		os.Exit(runAnalyze(args[1:], os.Stdout, os.Stderr, time.Now))
	case "help":
		if len(args) != 1 {
			fmt.Fprintln(os.Stderr, "Помилка: підкоманда help не приймає параметрів")
			os.Exit(2)
		}
		printHelp(os.Stdout)
		os.Exit(0)
	case "version":
		if len(args) != 1 {
			fmt.Fprintln(os.Stderr, "Помилка: підкоманда version не приймає параметрів")
			os.Exit(2)
		}
		fmt.Fprintf(os.Stdout, "%s %s\n", programName, version)
		os.Exit(0)
	default:
		fmt.Fprintf(os.Stderr, "Помилка: невідома підкоманда %q\n", args[0])
		fmt.Fprintln(os.Stderr, "Спробуйте: go run . -- help")
		os.Exit(2)
	}
}

func printHelp(w io.Writer) {
	fmt.Fprintln(w, "Назва: gold-price-analyzer")
	fmt.Fprintln(w, "Наскрізний варіант № 14: Ціна грама золота")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Використання:")
	fmt.Fprintln(w, "  go run . -- analyze --count 20 --subject \"2025\"")
	fmt.Fprintln(w, "  go run . -- analyze --mode online --count 20 --subject \"2025\" --seed 42 --save dataset.json")
	fmt.Fprintln(w, "  go run . -- analyze --mode offline")
	fmt.Fprintln(w, "  go run . -- analyze --mode offline --input dataset.json --report report.html")
	fmt.Fprintln(w, "  go run . -- analyze -h")
	fmt.Fprintln(w, "  go run . -- help")
	fmt.Fprintln(w, "  go run . -- version")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Режими analyze:")
	fmt.Fprintln(w, "  --mode online   виклик генератора; типове значення, --count і --subject обов'язкові")
	fmt.Fprintln(w, "  --mode offline  читання dataset.json без генератора; --input необов'язковий")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Параметри:")
	fmt.Fprintln(w, "  --count  кількість значень від 5 до 100 (лише online)")
	fmt.Fprintln(w, "  --subject рік/назва предметного набору (лише online)")
	fmt.Fprintln(w, "  --seed   необов'язкове seed (лише online)")
	fmt.Fprintln(w, "  --save   новий JSON-файл (лише online)")
	fmt.Fprintln(w, "  --input  JSON-файл для offline; типово dataset.json")
	fmt.Fprintln(w, "  --report новий HTML-файл у будь-якому режимі")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Наявні --save та --report не перезаписуються.")
}

func runAnalyze(args []string, stdout, stderr io.Writer, now func() time.Time) int {
	flags := flag.NewFlagSet("analyze", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {}

	mode := "online"
	count := 0
	subject := ""
	seed := int64(0)
	savePath := ""
	inputPath := ""
	reportPath := ""
	helpFlag := false

	flags.StringVar(&mode, "mode", "online", "режим online або offline")
	flags.IntVar(&count, "count", 0, "кількість значень")
	flags.StringVar(&subject, "subject", "", "предметний параметр")
	flags.Int64Var(&seed, "seed", 0, "seed генератора")
	flags.StringVar(&savePath, "save", "", "шлях нового JSON-файла")
	flags.StringVar(&inputPath, "input", "", "шлях JSON-файла")
	flags.StringVar(&reportPath, "report", "", "шлях нового HTML-файла")
	flags.BoolVar(&helpFlag, "h", false, "довідка")

	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			printHelp(stdout)
			return 0
		}
		return 2
	}
	if helpFlag {
		printHelp(stdout)
		return 0
	}
	if flags.NArg() != 0 {
		fmt.Fprintf(stderr, "Помилка: зайві позиційні аргументи: %s\n", strings.Join(flags.Args(), " "))
		return 2
	}

	visited := make(map[string]bool)
	flags.Visit(func(f *flag.Flag) { visited[f.Name] = true })

	for _, name := range []string{"mode", "count", "subject", "seed", "save", "input", "report"} {
		if visited[name] {
			switch name {
			case "mode":
				if strings.TrimSpace(mode) == "" {
					fmt.Fprintln(stderr, "Помилка: --mode не може бути порожнім")
					return 2
				}
			case "save", "input", "report":
				value := savePath
				if name == "input" {
					value = inputPath
				}
				if name == "report" {
					value = reportPath
				}
				if strings.TrimSpace(value) == "" {
					fmt.Fprintf(stderr, "Помилка: --%s не може бути порожнім шляхом\n", name)
					return 2
				}
			}
		}
	}

	mode = strings.TrimSpace(mode)
	if mode != "online" && mode != "offline" {
		fmt.Fprintf(stderr, "Помилка: невідомий режим %q; очікується online або offline\n", mode)
		return 2
	}

	if mode == "online" {
		if !visited["count"] {
			fmt.Fprintln(stderr, "Помилка: для online обов'язковий прапорець --count")
			return 2
		}
		if !visited["subject"] {
			fmt.Fprintln(stderr, "Помилка: для online обов'язковий прапорець --subject")
			return 2
		}
		if visited["input"] {
			fmt.Fprintln(stderr, "Помилка: --input заборонено в online")
			return 2
		}
		if count < analyzer.MinCount || count > analyzer.MaxCount {
			fmt.Fprintln(stderr, "Помилка: count має бути в межах 5–100")
			return 2
		}
		subject = strings.TrimSpace(subject)
		if subject == "" {
			fmt.Fprintln(stderr, "Помилка: --subject не може бути порожнім")
			return 2
		}
		if utf8.RuneCountInString(subject) > maxSubject {
			fmt.Fprintf(stderr, "Помилка: довжина --subject не може перевищувати %d символів\n", maxSubject)
			return 2
		}
	} else {
		if visited["count"] || visited["subject"] || visited["seed"] || visited["save"] {
			fmt.Fprintln(stderr, "Помилка: --count, --subject, --seed і --save заборонені в offline")
			return 2
		}
		if !visited["input"] {
			inputPath = "dataset.json"
		}
	}

	var dataset Dataset
	if mode == "online" {
		var prices []float64
		var err error
		if visited["seed"] {
			prices, err = goldprice.GenerateWithSeed(count, subject, seed)
		} else {
			prices, err = goldprice.Generate(count, subject)
		}
		if err != nil {
			fmt.Fprintf(stderr, "Помилка генерації: %v\n", err)
			return 1
		}
		if len(prices) != count {
			fmt.Fprintf(stderr, "Помилка генерації: очікувалося %d значень, отримано %d\n", count, len(prices))
			return 1
		}
		series, err := analyzer.NewGoldPriceSeries(subject, prices)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка отримання або перевірки даних: %v\n", err)
			return 1
		}
		dataset = Dataset{
			SchemaVersion: schemaVersion,
			VariantID:     variantID,
			Subject:       series.Subject,
			Count:         len(series.Prices),
			Values:        append([]float64(nil), series.Prices...),
			Unit:          "PLN",
			Origin: Origin{
				Generator:   "goldprice",
				RetrievedAt: now().UTC().Format(time.RFC3339),
			},
		}
		if visited["seed"] {
			seedCopy := seed
			dataset.Seed = &seedCopy
		}
	} else {
		loaded, err := readDataset(inputPath)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка читання або перевірки JSON %q: %v\n", inputPath, err)
			return 1
		}
		dataset = loaded
	}

	result, err := analyzeDataset(dataset)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка отримання або перевірки даних: %v\n", err)
		return 1
	}

	printResult(stdout, result)

	var jsonBytes []byte
	if mode == "online" && visited["save"] {
		jsonBytes, err = encodeDataset(dataset)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка підготовки JSON: %v\n", err)
			return 1
		}
	}

	var reportBytes []byte
	if visited["report"] {
		if mode == "online" && visited["save"] && samePath(savePath, reportPath) {
			fmt.Fprintln(stderr, "Помилка: --save і --report повинні вказувати на різні файли")
			return 2
		}
		if mode == "offline" && samePath(inputPath, reportPath) {
			fmt.Fprintln(stderr, "Помилка: --input і --report не можуть вказувати на той самий файл")
			return 2
		}
		view := report.View{
			Title:         "Звіт про ціни грама золота",
			VariantNumber: variantID,
			VariantName:   "Ціна грама золота",
			Subject:       dataset.Subject,
			Unit:          dataset.Unit,
			Origin:        dataset.Origin.Generator,
			RunMode:       mode,
			RetrievedAt:   dataset.Origin.RetrievedAt,
			CreatedAt:     now().UTC().Format(time.RFC3339),
			Seed:          "",
			Values:        make([]report.ValueRow, len(dataset.Values)),
			Statistics:    result.Statistics,
			Categories:    result.Categories,
			Repeats:       result.Repeats,
		}
		if dataset.Seed != nil {
			view.Seed = fmt.Sprintf("%d", *dataset.Seed)
		}
		for i, value := range dataset.Values {
			view.Values[i] = report.ValueRow{Position: i + 1, Value: value}
		}
		reportBytes, err = report.Render(view)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка підготовки HTML-шаблону: %v\n", err)
			return 1
		}
	}

	if mode == "online" && visited["save"] {
		if err := writeExclusive(savePath, jsonBytes); err != nil {
			fmt.Fprintf(stderr, "Помилка запису JSON %q: %v\n", savePath, err)
			return 1
		}
		fmt.Fprintf(stdout, "\nJSON набору збережено: %s\n", savePath)
	}
	if visited["report"] {
		if err := writeExclusive(reportPath, reportBytes); err != nil {
			if mode == "online" && visited["save"] {
				fmt.Fprintf(stdout, "\nJSON набору вже створено: %s\n", savePath)
			}
			fmt.Fprintf(stderr, "Помилка запису HTML %q: %v\n", reportPath, err)
			return 1
		}
		fmt.Fprintf(stdout, "\nHTML-звіт створено: %s\n", reportPath)
	}
	return 0
}

func analyzeDataset(dataset Dataset) (analyzer.AnalysisResult, error) {
	series, err := analyzer.NewGoldPriceSeries(dataset.Subject, dataset.Values)
	if err != nil {
		return analyzer.AnalysisResult{}, err
	}
	statistics, err := series.CalculateStatistics()
	if err != nil {
		return analyzer.AnalysisResult{}, err
	}
	categories, err := series.CalculateCategories()
	if err != nil {
		return analyzer.AnalysisResult{}, err
	}
	return analyzer.AnalysisResult{
		Subject:    dataset.Subject,
		Prices:     series.Prices,
		Statistics: statistics,
		Categories: categories,
		Repeats:    series.CalculateRepeats(),
	}, nil
}

func printResult(stdout io.Writer, result analyzer.AnalysisResult) {
	fmt.Fprintf(stdout, "\nЦіна грама золота за рік %q: [", result.Subject)
	for i, price := range result.Prices {
		if i > 0 {
			fmt.Fprint(stdout, ", ")
		}
		fmt.Fprintf(stdout, "%.2f", price)
	}
	fmt.Fprintln(stdout, "] PLN")
	fmt.Fprintf(stdout, "Кількість спостережень: %d\n", result.Statistics.Count)
	fmt.Fprintf(stdout, "Сума: %.2f PLN\n", result.Statistics.Sum)
	fmt.Fprintf(stdout, "Мінімальна ціна: %.2f PLN\n", result.Statistics.Min)
	fmt.Fprintf(stdout, "Максимальна ціна: %.2f PLN\n", result.Statistics.Max)
	fmt.Fprintf(stdout, "Середня ціна: %.2f PLN\n", result.Statistics.Average)
	fmt.Fprintln(stdout, "Кількість значень за категоріями:")
	for _, category := range result.Categories {
		fmt.Fprintf(stdout, "  %s: %d\n", category.Name, category.Count)
	}
	fmt.Fprintln(stdout, "\nПовтори:")
	if len(result.Repeats) == 0 {
		fmt.Fprintln(stdout, "  повторів немає")
	} else {
		for _, repeat := range result.Repeats {
			fmt.Fprintf(stdout, "  %.2f PLN — %d появ(и)\n", repeat.Price, repeat.Frequency)
		}
	}
}

func encodeDataset(dataset Dataset) ([]byte, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(&dataset); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func readDataset(path string) (Dataset, error) {
	file, err := os.Open(path)
	if err != nil {
		return Dataset{}, err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return Dataset{}, err
	}
	if info.IsDir() {
		return Dataset{}, fmt.Errorf("шлях є каталогом, очікується файл")
	}

	limited := io.LimitReader(file, maxJSONSize+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return Dataset{}, err
	}
	if len(data) > maxJSONSize {
		return Dataset{}, fmt.Errorf("розмір JSON перевищує 1 MiB")
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var dataset Dataset
	if err := decoder.Decode(&dataset); err != nil {
		return Dataset{}, fmt.Errorf("некоректний JSON: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return Dataset{}, fmt.Errorf("знайдено другий JSON-документ")
		}
		return Dataset{}, fmt.Errorf("знайдено текст після JSON-документа")
	}
	var rawFields map[string]json.RawMessage
	if err := json.Unmarshal(data, &rawFields); err != nil {
		return Dataset{}, fmt.Errorf("некоректний JSON: %w", err)
	}
	if seedRaw, exists := rawFields["seed"]; exists {
		if strings.TrimSpace(string(seedRaw)) == "null" {
			return Dataset{}, fmt.Errorf("seed не може бути null")
		}
	}
	if err := validateDataset(dataset); err != nil {
		return Dataset{}, err
	}
	return dataset, nil
}

func validateDataset(dataset Dataset) error {
	if dataset.SchemaVersion != schemaVersion {
		return fmt.Errorf("непідтримувана версія схеми: %d", dataset.SchemaVersion)
	}
	if dataset.VariantID != variantID {
		return fmt.Errorf("чужий або невідомий варіант: %q", dataset.VariantID)
	}
	if strings.TrimSpace(dataset.Subject) == "" {
		return fmt.Errorf("предметний параметр порожній")
	}
	if utf8.RuneCountInString(dataset.Subject) > maxSubject {
		return fmt.Errorf("предметний параметр занадто довгий")
	}
	if dataset.Count < analyzer.MinCount || dataset.Count > analyzer.MaxCount {
		return fmt.Errorf("кількість поза межами 5–100")
	}
	if len(dataset.Values) != dataset.Count {
		return fmt.Errorf("count не збігається з кількістю значень")
	}
	if dataset.Unit != "PLN" {
		return fmt.Errorf("невідома одиниця вимірювання: %q", dataset.Unit)
	}
	if dataset.Origin.Generator == "" {
		return fmt.Errorf("відсутнє походження generator")
	}
	if _, err := time.Parse(time.RFC3339, dataset.Origin.RetrievedAt); err != nil {
		return fmt.Errorf("некоректний retrievedAt: %w", err)
	}
	if dataset.Origin.Generator != "goldprice" {
		return fmt.Errorf("невідоме походження generator: %q", dataset.Origin.Generator)
	}
	if _, err := analyzer.NewGoldPriceSeries(dataset.Subject, dataset.Values); err != nil {
		return err
	}
	return nil
}

func samePath(a, b string) bool {
	cleanA, errA := filepath.Abs(filepath.Clean(a))
	cleanB, errB := filepath.Abs(filepath.Clean(b))
	if errA != nil || errB != nil {
		return filepath.Clean(a) == filepath.Clean(b)
	}
	return strings.EqualFold(cleanA, cleanB)
}

func writeExclusive(path string, data []byte) (err error) {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	if err != nil {
		return err
	}
	written, writeErr := file.Write(data)
	if writeErr == nil && written != len(data) {
		writeErr = io.ErrShortWrite
	}
	if writeErr != nil {
		file.Close()
		removeErr := os.Remove(path)
		if removeErr != nil && !os.IsNotExist(removeErr) {
			return fmt.Errorf("%w; також не вдалося прибрати неповний файл: %v", writeErr, removeErr)
		}
		return writeErr
	}
	if err = file.Close(); err != nil {
		removeErr := os.Remove(path)
		if removeErr != nil && !os.IsNotExist(removeErr) {
			return fmt.Errorf("%w; також не вдалося прибрати неповний файл: %v", err, removeErr)
		}
		return err
	}
	return nil
}
