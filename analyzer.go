package analyzer

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	MinCount = 5
	MaxCount = 100
	MinPrice = 100.0
	MaxPrice = 600.0
)

type GoldPriceSeries struct {
	Subject string
	Prices  []float64
}

type Statistics struct {
	Count   int
	Sum     float64
	Min     float64
	Max     float64
	Average float64
}

type Category struct {
	Name  string
	Count int
}

type Repeat struct {
	Price     float64
	Frequency int
}

type AnalysisResult struct {
	Subject    string
	Prices     []float64
	Statistics Statistics
	Categories []Category
	Repeats    []Repeat
}

func NewGoldPriceSeries(subject string, prices []float64) (GoldPriceSeries, error) {
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return GoldPriceSeries{}, fmt.Errorf("предметний параметр не може бути порожнім")
	}
	if utf8.RuneCountInString(subject) > 100 {
		return GoldPriceSeries{}, fmt.Errorf("предметний параметр не може перевищувати 100 символів")
	}
	if len(prices) < MinCount || len(prices) > MaxCount {
		return GoldPriceSeries{}, fmt.Errorf("кількість значень має бути в межах %d–%d", MinCount, MaxCount)
	}
	for _, price := range prices {
		if math.IsNaN(price) || math.IsInf(price, 0) || price < MinPrice || price > MaxPrice {
			return GoldPriceSeries{}, fmt.Errorf("значення %v поза діапазоном 100–600 PLN", price)
		}
	}
	return GoldPriceSeries{Subject: subject, Prices: prices}, nil
}

func (s GoldPriceSeries) CalculateStatistics() (Statistics, error) {
	if len(s.Prices) == 0 {
		return Statistics{}, fmt.Errorf("набір значень порожній")
	}
	sum := 0.0
	min := s.Prices[0]
	max := s.Prices[0]
	for _, price := range s.Prices {
		sum += price
		if price < min {
			min = price
		}
		if price > max {
			max = price
		}
	}
	return Statistics{
		Count:   len(s.Prices),
		Sum:     sum,
		Min:     min,
		Max:     max,
		Average: sum / float64(len(s.Prices)),
	}, nil
}

func (s GoldPriceSeries) CalculateCategories() ([]Category, error) {
	if len(s.Prices) == 0 {
		return nil, fmt.Errorf("набір значень порожній")
	}
	low, moderate, high, peak := 0, 0, 0, 0
	for _, price := range s.Prices {
		switch {
		case price < 200:
			low++
		case price < 300:
			moderate++
		case price < 450:
			high++
		default:
			peak++
		}
	}
	return []Category{
		{Name: "Низька (100–199.99)", Count: low},
		{Name: "Помірна (200–299.99)", Count: moderate},
		{Name: "Висока (300–449.99)", Count: high},
		{Name: "Пікова (450–600)", Count: peak},
	}, nil
}

func (s GoldPriceSeries) CalculateRepeats() []Repeat {
	frequencies := make(map[float64]int)
	for _, price := range s.Prices {
		frequencies[price]++
	}

	repeatedPrices := make([]float64, 0)
	for price, frequency := range frequencies {
		if frequency > 1 {
			repeatedPrices = append(repeatedPrices, price)
		}
	}
	sort.Float64s(repeatedPrices)

	repeats := make([]Repeat, 0, len(repeatedPrices))
	for _, price := range repeatedPrices {
		repeats = append(repeats, Repeat{Price: price, Frequency: frequencies[price]})
	}
	return repeats
}
