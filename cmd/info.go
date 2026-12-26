package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/kaspermunck/dstcli/dst"
	"github.com/spf13/cobra"
)

func newInfoCmd() *cobra.Command {
	var allValues bool

	cmd := &cobra.Command{
		Use:   "info <table-id>",
		Short: "Show metadata for a table (variables and allowed values)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			info, err := client.TableInfo(lang, args[0])
			if err != nil {
				return err
			}
			return printInfo(info, allValues)
		},
	}

	cmd.Flags().BoolVar(&allValues, "all-values", false, "Show all allowed values without truncation")
	return cmd
}

func printInfo(info *dst.TableInfo, allValues bool) error {
	if envelope {
		return dst.WriteEnvelope(os.Stdout, "TableInfo", info)
	}
	switch format {
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(info)
	case "csv":
		return fmt.Errorf("info does not support --format csv; use --format json to get machine-readable output")
	}

	// Header section.
	fmt.Printf("Table:       %s\n", info.ID)
	fmt.Printf("Name:        %s\n", info.Text)
	if info.Description != "" {
		fmt.Printf("Description: %s\n", info.Description)
	}
	fmt.Printf("Unit:        %s\n", info.Unit)
	fmt.Printf("Updated:     %s\n", info.Updated)
	fmt.Println()

	// Variables section.
	for _, v := range info.Variables {
		timeTag := ""
		if v.Time {
			timeTag = " [time]"
		}
		fmt.Printf("Variable: %s  (%s)%s\n", v.ID, v.Text, timeTag)
		fmt.Printf("  Eliminable: %s\n", boolStr(v.Elimination))

		maxValues := len(v.Values)
		truncated := false
		if !allValues && maxValues > 20 {
			maxValues = 20
			truncated = true
		}

		headers := []string{"Value ID", "Label"}
		rows := make([][]string, maxValues)
		for i, val := range v.Values[:maxValues] {
			rows[i] = []string{val.ID, val.Text}
		}
		// Indent the tabwriter output to align under the variable header.
		var sb strings.Builder
		dst.WriteTable(&sb, headers, rows)
		for _, line := range strings.Split(strings.TrimRight(sb.String(), "\n"), "\n") {
			fmt.Printf("  %s\n", line)
		}

		if truncated {
			fmt.Printf("  ... and %d more values (use --all-values to show all)\n", len(v.Values)-20)
		}
		fmt.Println()
	}
	return nil
}
