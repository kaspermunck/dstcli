package cmd

import (
	"encoding/json"
	"os"

	"github.com/kaspermunck/dstcli/dst"
	"github.com/spf13/cobra"
)

func newSubjectsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "subjects",
		Short: "List all statistical subjects",
		RunE: func(cmd *cobra.Command, args []string) error {
			subjects, err := client.Subjects(lang)
			if err != nil {
				return err
			}
			return printSubjects(subjects)
		},
	}
}

func printSubjects(subjects []dst.Subject) error {
	if envelope {
		return dst.WriteEnvelope(os.Stdout, "Subject", subjects)
	}
	switch format {
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(subjects)
	case "csv":
		headers := []string{"ID", "Description", "Has Sub-Subjects"}
		rows := subjectRows(subjects)
		return dst.WriteCSV(os.Stdout, headers, rows)
	default:
		headers := []string{"ID", "Description", "Has Sub-Subjects"}
		dst.WriteTable(os.Stdout, headers, subjectRows(subjects))
		return nil
	}
}

func subjectRows(subjects []dst.Subject) [][]string {
	rows := make([][]string, 0, len(subjects))
	for _, s := range subjects {
		rows = append(rows, []string{s.ID, dst.Truncate(s.Description, 60), boolStr(s.HasSubjects)})
	}
	return rows
}
