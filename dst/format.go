package dst

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

// WriteTable renders rows as an aligned table using tabwriter.
// headers is the column names; rows is the data.
func WriteTable(w io.Writer, headers []string, rows [][]string) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, strings.Join(headers, "\t"))
	sep := make([]string, len(headers))
	for i, h := range headers {
		sep[i] = strings.Repeat("-", len(h))
	}
	fmt.Fprintln(tw, strings.Join(sep, "\t"))
	for _, row := range rows {
		fmt.Fprintln(tw, strings.Join(row, "\t"))
	}
	tw.Flush()
}

// WriteCSV renders rows as CSV with a header row.
func WriteCSV(w io.Writer, headers []string, rows [][]string) error {
	cw := csv.NewWriter(w)
	if err := cw.Write(headers); err != nil {
		return err
	}
	if err := cw.WriteAll(rows); err != nil {
		return err
	}
	cw.Flush()
	return cw.Error()
}

// FlattenDataset converts a JSON-stat 1.x Dataset into header + rows.
// Headers are the dimension labels followed by "Value".
// Each row contains human-readable labels for each dimension plus the value.
func FlattenDataset(ds Dataset) (headers []string, rows [][]string, err error) {
	if len(ds.ID) == 0 {
		return nil, nil, fmt.Errorf("dataset has no dimensions")
	}
	if len(ds.ID) != len(ds.Size) {
		return nil, nil, fmt.Errorf("dataset dimension mismatch: %d ids but %d sizes", len(ds.ID), len(ds.Size))
	}

	// Compute expected total number of values.
	total := 1
	for _, s := range ds.Size {
		total *= s
	}
	if len(ds.Value) != total {
		return nil, nil, fmt.Errorf("value count %d does not match dimension product %d", len(ds.Value), total)
	}

	// Build headers from dimension labels.
	headers = make([]string, len(ds.ID)+1)
	for i, id := range ds.ID {
		dim, ok := ds.Dimensions[id]
		if !ok {
			return nil, nil, fmt.Errorf("dimension %q not found in dataset", id)
		}
		headers[i] = dim.Label
	}
	headers[len(ds.ID)] = "Value"

	// For each dimension, build an index→key map (invert the key→index map).
	idxToKey := make([]map[int]string, len(ds.ID))
	for i, id := range ds.ID {
		dim := ds.Dimensions[id]
		m := make(map[int]string, len(dim.Category.Index))
		for key, idx := range dim.Category.Index {
			m[idx] = key
		}
		idxToKey[i] = m
	}

	// Compute strides for row-major order.
	strides := make([]int, len(ds.Size))
	strides[len(ds.Size)-1] = 1
	for i := len(ds.Size) - 2; i >= 0; i-- {
		strides[i] = strides[i+1] * ds.Size[i+1]
	}

	// Flatten values into rows.
	rows = make([][]string, total)
	for k := 0; k < total; k++ {
		row := make([]string, len(ds.ID)+1)
		for i, id := range ds.ID {
			dimIdx := (k / strides[i]) % ds.Size[i]
			key, ok := idxToKey[i][dimIdx]
			if !ok {
				return nil, nil, fmt.Errorf("dimension %q: no key for index %d", id, dimIdx)
			}
			label := ds.Dimensions[id].Category.Label[key]
			if label == "" {
				label = key
			}
			row[i] = label
		}
		// Format value: may be nil (suppressed), int, or float.
		v := ds.Value[k]
		switch val := v.(type) {
		case nil:
			row[len(ds.ID)] = "."
		case float64:
			if val == float64(int64(val)) {
				row[len(ds.ID)] = fmt.Sprintf("%d", int64(val))
			} else {
				row[len(ds.ID)] = fmt.Sprintf("%g", val)
			}
		default:
			row[len(ds.ID)] = fmt.Sprintf("%v", val)
		}
		rows[k] = row
	}

	return headers, rows, nil
}

// Truncate shortens s to max runes, appending "…" if truncated.
func Truncate(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max-1]) + "…"
}
