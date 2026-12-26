package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/kaspermunck/dstcli/dst"
	"github.com/spf13/cobra"
)

func newTablesCmd() *cobra.Command {
	var subjectID string

	cmd := &cobra.Command{
		Use:   "tables",
		Short: "List available statistical tables",
		RunE: func(cmd *cobra.Command, args []string) error {
			tables, err := client.Tables(lang, subjectID)
			if err != nil {
				return err
			}
			if len(tables) > 50 && format == "table" {
				fmt.Fprintf(os.Stderr, "Showing %d tables. Use --subject to filter by subject ID.\n\n", len(tables))
			}
			return printTables(tables)
		},
	}

	cmd.Flags().StringVar(&subjectID, "subject", "", "Filter by subject ID")
	return cmd
}

func printTables(tables []dst.Table) error {
	if envelope {
		return dst.WriteEnvelope(os.Stdout, "Table", tables)
	}
	switch format {
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(tables)
	case "csv":
		return dst.WriteCSV(os.Stdout, tableHeaders(), tableRows(tables))
	default:
		dst.WriteTable(os.Stdout, tableHeaders(), tableRows(tables))
		return nil
	}
}

func tableHeaders() []string {
	return []string{"ID", "Description", "Unit", "First Period", "Latest Period", "Updated"}
}

func tableRows(tables []dst.Table) [][]string {
	rows := make([][]string, 0, len(tables))
	for _, t := range tables {
		rows = append(rows, []string{
			t.ID,
			dst.Truncate(t.Text, 50),
			t.Unit,
			t.FirstPeriod,
			t.LatestPeriod,
			t.Updated,
		})
	}
	return rows
}
