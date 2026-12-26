package dst

import (
	"encoding/json"
	"fmt"
)

// Subject represents a statistical category from /subjects.
type Subject struct {
	ID          string    `json:"id"`
	Description string    `json:"description"`
	Active      bool      `json:"active"`
	HasSubjects bool      `json:"hasSubjects"`
	Subjects    []Subject `json:"subjects,omitempty"`
}

// Table represents a statistical table entry from /tables.
type Table struct {
	ID           string   `json:"id"`
	Text         string   `json:"text"`
	Unit         string   `json:"unit"`
	Updated      string   `json:"updated"`
	FirstPeriod  string   `json:"firstPeriod"`
	LatestPeriod string   `json:"latestPeriod"`
	Active       bool     `json:"active"`
	Variables    []string `json:"variables"`
}

// Value is a single allowed value within a variable.
type Value struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

// Variable is a dimension/variable within a table.
type Variable struct {
	ID          string  `json:"id"`
	Text        string  `json:"text"`
	Elimination bool    `json:"elimination"`
	Time        bool    `json:"time"`
	Values      []Value `json:"values"`
}

// Contact is a statistician contact for a table.
type Contact struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Mail  string `json:"mail"`
}

// TableInfo is the metadata for a specific table from /tableinfo/{id}.
type TableInfo struct {
	ID          string     `json:"id"`
	Text        string     `json:"text"`
	Description string     `json:"description"`
	Unit        string     `json:"unit"`
	Updated     string     `json:"updated"`
	Active      bool       `json:"active"`
	Contacts    []Contact  `json:"contacts"`
	Variables   []Variable `json:"variables"`
}

// VariableFilter is one dimension filter in a data request.
type VariableFilter struct {
	Code   string   `json:"code"`
	Values []string `json:"values"`
}

// DataRequest is the POST body for /data.
type DataRequest struct {
	Table     string           `json:"table"`
	Format    string           `json:"format"`
	Lang      string           `json:"lang"`
	Variables []VariableFilter `json:"variables"`
}

// DataResponse is the root JSON-stat response from /data.
type DataResponse struct {
	Dataset RawDataset `json:"dataset"`
}

// RawDataset is the raw JSON-stat 1.x dataset where "id", "size", "role"
// live inside the "dimension" object alongside actual dimension keys.
type RawDataset struct {
	// Dimension holds all keys including "id", "size", "role" as raw JSON.
	Dimension map[string]json.RawMessage `json:"dimension"`
	Value     []any                      `json:"value"`
	Label     string                     `json:"label"`
	Updated   string                     `json:"updated"`
}

// Dataset is the parsed, structured form of RawDataset.
type Dataset struct {
	ID        []string
	Size      []int
	Dimensions map[string]Dimension
	Value      []any
	Label      string
	Updated    string
}

// Dimension is one axis of the dataset.
type Dimension struct {
	Label    string
	Category DimensionCategory
}

// DimensionCategory maps value keys to indices and labels.
type DimensionCategory struct {
	Index map[string]int
	Label map[string]string
}

// Parse extracts a structured Dataset from the raw JSON-stat 1.x format.
// In JSON-stat 1.x, "id", "size", and "role" are nested inside "dimension"
// alongside actual dimension objects.
func (r RawDataset) Parse() (*Dataset, error) {
	ds := &Dataset{
		Value:      r.Value,
		Label:      r.Label,
		Updated:    r.Updated,
		Dimensions: make(map[string]Dimension),
	}

	// Extract "id" (order of dimensions).
	if raw, ok := r.Dimension["id"]; ok {
		if err := json.Unmarshal(raw, &ds.ID); err != nil {
			return nil, fmt.Errorf("parsing dimension id: %w", err)
		}
	}
	if len(ds.ID) == 0 {
		return nil, fmt.Errorf("dataset missing dimension order ('id' field)")
	}

	// Extract "size" (cardinality of each dimension).
	if raw, ok := r.Dimension["size"]; ok {
		if err := json.Unmarshal(raw, &ds.Size); err != nil {
			return nil, fmt.Errorf("parsing dimension size: %w", err)
		}
	}
	if len(ds.Size) == 0 {
		return nil, fmt.Errorf("dataset missing dimension sizes ('size' field)")
	}
	if len(ds.ID) != len(ds.Size) {
		return nil, fmt.Errorf("dataset dimension mismatch: %d ids but %d sizes", len(ds.ID), len(ds.Size))
	}

	// Parse each actual dimension (skip "id", "size", "role").
	skip := map[string]bool{"id": true, "size": true, "role": true}
	for key, raw := range r.Dimension {
		if skip[key] {
			continue
		}
		var d struct {
			Label    string `json:"label"`
			Category struct {
				Index map[string]int    `json:"index"`
				Label map[string]string `json:"label"`
			} `json:"category"`
		}
		if err := json.Unmarshal(raw, &d); err != nil {
			return nil, fmt.Errorf("parsing dimension %q: %w", key, err)
		}
		ds.Dimensions[key] = Dimension{
			Label: d.Label,
			Category: DimensionCategory{
				Index: d.Category.Index,
				Label: d.Category.Label,
			},
		}
	}

	return ds, nil
}
