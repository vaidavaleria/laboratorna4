package analyzer

import (
	"math"
	"reflect"
	"testing"
)

func TestCountBoundaries(t *testing.T) {
	for _, count := range []int{MinCount, MaxCount} {
		prices := make([]float64, count)
		for i := range prices {
			prices[i] = 200
		}
		series, err := NewGoldPriceSeries("2025", prices)
		if err != nil {
			t.Fatalf("count %d should be accepted: %v", count, err)
		}
		if got := len(series.Prices); got != count {
			t.Fatalf("count %d: got %d", count, got)
		}
	}

	for _, count := range []int{MinCount - 1, MaxCount + 1} {
		prices := make([]float64, count)
		for i := range prices {
			prices[i] = 200
		}
		if _, err := NewGoldPriceSeries("2025", prices); err == nil {
			t.Fatalf("count %d should be rejected", count)
		}
	}
}

func TestGoldPriceSeries(t *testing.T) {
	tests := []struct {
		name           string
		subject        string
		prices         []float64
		wantCount      int
		wantSum        float64
		wantMin        float64
		wantMax        float64
		wantAvg        float64
		wantCategories []Category
		wantRepeats    []Repeat
		wantError      bool
	}{
		{
			name:      "коректний набор",
			subject:   "2025",
			prices:    []float64{100, 199.99, 200, 299.99, 300, 449.99, 450, 600, 245.75, 245.75},
			wantCount: 10,
			wantSum:   3091.47,
			wantMin:   100,
			wantMax:   600,
			wantAvg:   309.147,
			wantCategories: []Category{
				{Name: "Низька (100–199.99)", Count: 2},
				{Name: "Помірна (200–299.99)", Count: 4},
				{Name: "Висока (300–449.99)", Count: 2},
				{Name: "Пікова (450–600)", Count: 2},
			},
			wantRepeats: []Repeat{{Price: 245.75, Frequency: 2}},
		},
		{
			name:      "граничні значення категорій",
			subject:   "2025",
			prices:    []float64{100, 199.99, 200, 299.99, 300, 449.99, 450, 600, 250, 350},
			wantCount: 10,
			wantMin:   100,
			wantMax:   600,
			wantCategories: []Category{
				{Name: "Низька (100–199.99)", Count: 2},
				{Name: "Помірна (200–299.99)", Count: 3},
				{Name: "Висока (300–449.99)", Count: 3},
				{Name: "Пікова (450–600)", Count: 2},
			},
			wantRepeats: []Repeat{},
		},
		{
			name:        "набор без повторів",
			subject:     "2025",
			prices:      []float64{110, 220, 330, 440, 550},
			wantCount:   5,
			wantMin:     110,
			wantMax:     550,
			wantRepeats: []Repeat{},
		},
		{
			name:        "набор з повтором",
			subject:     "2025",
			prices:      []float64{165.40, 245.75, 365.20, 515.85, 245.75},
			wantCount:   5,
			wantSum:     1537.95,
			wantMin:     165.40,
			wantMax:     515.85,
			wantAvg:     307.59,
			wantRepeats: []Repeat{{Price: 245.75, Frequency: 2}},
		},
		{
			name:      "порожній набор",
			subject:   "2025",
			prices:    nil,
			wantError: true,
		},
		{
			name:      "недостатньо значень",
			subject:   "2025",
			prices:    []float64{100, 200, 300, 400},
			wantError: true,
		},
		{
			name:      "значення нижче диапазону",
			subject:   "2025",
			prices:    []float64{99.99, 200, 300, 400, 500},
			wantError: true,
		},
		{
			name:      "значення вище диапазону",
			subject:   "2025",
			prices:    []float64{100, 200, 300, 400, 600.01},
			wantError: true,
		},
		{
			name:      "NaN поза диапазоном",
			subject:   "2025",
			prices:    []float64{100, 200, 300, 400, math.NaN()},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			series, err := NewGoldPriceSeries(tt.subject, tt.prices)
			if tt.wantError {
				if err == nil {
					t.Fatalf("очікувана помилка, отримано успіх")
				}
				return
			}
			if err != nil {
				t.Fatalf("неочікувана помилка конструктора: %v", err)
			}

			statistics, err := series.CalculateStatistics()
			if err != nil {
				t.Fatalf("неочікувана помилка статистики: %v", err)
			}
			categories, err := series.CalculateCategories()
			if err != nil {
				t.Fatalf("неочікувана помилка категорій: %v", err)
			}
			repeats := series.CalculateRepeats()
			if tt.wantCount != 0 && statistics.Count != tt.wantCount {
				t.Errorf("кількість: очікувана %d, отримана %d", tt.wantCount, statistics.Count)
			}
			if tt.wantSum != 0 && math.Abs(statistics.Sum-tt.wantSum) > 0.0001 {
				t.Errorf("сума: очікувана %.4f, отримана %.4f", tt.wantSum, statistics.Sum)
			}
			if tt.wantMin != 0 && statistics.Min != tt.wantMin {
				t.Errorf("мінімум: очікуваний %.2f, отриманий %.2f", tt.wantMin, statistics.Min)
			}
			if tt.wantMax != 0 && statistics.Max != tt.wantMax {
				t.Errorf("максимум: очікуваний %.2f, отриманий %.2f", tt.wantMax, statistics.Max)
			}
			if tt.wantAvg != 0 && math.Abs(statistics.Average-tt.wantAvg) > 0.0001 {
				t.Errorf("середнє: очікуване %.4f, отримане %.4f", tt.wantAvg, statistics.Average)
			}
			if tt.wantCategories != nil && !reflect.DeepEqual(categories, tt.wantCategories) {
				t.Errorf("категорії: очікувано %#v, отримано %#v", tt.wantCategories, categories)
			}
			if !reflect.DeepEqual(repeats, tt.wantRepeats) {
				t.Errorf("повтори: очікувано %#v, отримано %#v", tt.wantRepeats, repeats)
			}
		})
	}
}
