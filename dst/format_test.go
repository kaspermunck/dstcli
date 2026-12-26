package dst

import (
	"strings"
	"testing"
)

func TestFlattenDataset_basic(t *testing.T) {
	// 2 genders × 2 years = 4 values
	ds := Dataset{
		ID:   []string{"KON", "Tid"},
		Size: []int{2, 2},
		Dimensions: map[string]Dimension{
			"KON": {
				Label: "sex",
				Category: DimensionCategory{
					Index: map[string]int{"M": 0, "K": 1},
					Label: map[string]string{"M": "Men", "K": "Women"},
				},
			},
			"Tid": {
				Label: "time",
				Category: DimensionCategory{
					Index: map[string]int{"2020": 0, "2021": 1},
					Label: map[string]string{"2020": "2020", "2021": "2021"},
				},
			},
		},
		Value: []any{float64(100), float64(110), float64(90), float64(95)},
	}

	headers, rows, err := FlattenDataset(ds)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(headers) != 3 {
		t.Fatalf("expected 3 headers, got %d", len(headers))
	}
	if headers[0] != "sex" || headers[1] != "time" || headers[2] != "Value" {
		t.Errorf("unexpected headers: %v", headers)
	}
	if len(rows) != 4 {
		t.Fatalf("expected 4 rows, got %d", len(rows))
	}

	// Row 0: Men / 2020 / 100
	if rows[0][0] != "Men" || rows[0][1] != "2020" || rows[0][2] != "100" {
		t.Errorf("unexpected row 0: %v", rows[0])
	}
	// Row 1: Men / 2021 / 110
	if rows[1][0] != "Men" || rows[1][1] != "2021" || rows[1][2] != "110" {
		t.Errorf("unexpected row 1: %v", rows[1])
	}
	// Row 2: Women / 2020 / 90
	if rows[2][0] != "Women" || rows[2][1] != "2020" || rows[2][2] != "90" {
		t.Errorf("unexpected row 2: %v", rows[2])
	}
}

func TestFlattenDataset_suppressedValue(t *testing.T) {
	ds := Dataset{
		ID:   []string{"KON"},
		Size: []int{2},
		Dimensions: map[string]Dimension{
			"KON": {
				Label: "sex",
				Category: DimensionCategory{
					Index: map[string]int{"M": 0, "K": 1},
					Label: map[string]string{"M": "Men", "K": "Women"},
				},
			},
		},
		Value: []any{float64(100), nil},
	}

	_, rows, err := FlattenDataset(ds)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rows[1][1] != "." {
		t.Errorf("expected suppressed value to be '.', got %q", rows[1][1])
	}
}

func TestFlattenDataset_mismatchedIDSize(t *testing.T) {
	ds := Dataset{
		ID:         []string{"KON", "Tid"},
		Size:       []int{2}, // wrong — should be 2 entries
		Dimensions: map[string]Dimension{},
		Value:      []any{},
	}
	_, _, err := FlattenDataset(ds)
	if err == nil {
		t.Fatal("expected error for mismatched ID/Size, got nil")
	}
	if !strings.Contains(err.Error(), "mismatch") {
		t.Errorf("expected mismatch error, got: %v", err)
	}
}

func TestFlattenDataset_emptyDataset(t *testing.T) {
	ds := Dataset{}
	_, _, err := FlattenDataset(ds)
	if err == nil {
		t.Fatal("expected error for empty dataset, got nil")
	}
}

func TestFlattenDataset_floatValue(t *testing.T) {
	ds := Dataset{
		ID:   []string{"KON"},
		Size: []int{1},
		Dimensions: map[string]Dimension{
			"KON": {
				Label: "sex",
				Category: DimensionCategory{
					Index: map[string]int{"M": 0},
					Label: map[string]string{"M": "Men"},
				},
			},
		},
		Value: []any{float64(123.45)},
	}
	_, rows, err := FlattenDataset(ds)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rows[0][1] != "123.45" {
		t.Errorf("unexpected float value: %q", rows[0][1])
	}
}

func TestTruncate(t *testing.T) {
	cases := []struct {
		input    string
		max      int
		expected string
	}{
		{"hello", 10, "hello"},
		{"hello world", 8, "hello w…"},
		{"æøå", 2, "æ…"},
		{"", 5, ""},
	}
	for _, c := range cases {
		got := Truncate(c.input, c.max)
		if got != c.expected {
			t.Errorf("Truncate(%q, %d) = %q, want %q", c.input, c.max, got, c.expected)
		}
	}
}
