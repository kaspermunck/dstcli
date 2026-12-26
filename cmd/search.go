package cmd

import (
	"fmt"
	"strings"

	"github.com/kaspermunck/dstcli/dst"
	"github.com/spf13/cobra"
)

func newSearchCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "search <query>",
		Short: "Search tables by keyword (client-side)",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := strings.ToLower(strings.Join(args, " "))

			tables, err := client.Tables(lang, "")
			if err != nil {
				return err
			}

			var matched []dst.Table
			for _, t := range tables {
				if strings.Contains(strings.ToLower(t.Text), query) {
					matched = append(matched, t)
				}
			}

			if len(matched) == 0 {
				fmt.Printf("No tables found matching %q\n", query)
				return nil
			}

			return printTables(matched)
		},
	}
}
