package cmd

import (
	"fmt"
	"os"

	"github.com/kaspermunck/dstcli/dst"
	"github.com/spf13/cobra"
)

var (
	client   dst.Client
	lang     string
	format   string
	envelope bool
)

func newRootCmd(version string) *cobra.Command {
	root := &cobra.Command{
		Use:     "dstcli",
		Short:   "Query Danmarks Statistik (DST) from the command line",
		Version: version,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if lang != "en" && lang != "da" {
				return fmt.Errorf("unknown language %q: must be en or da", lang)
			}
			if format != "table" && format != "json" && format != "csv" {
				return fmt.Errorf("unknown format %q: must be table, json, or csv", format)
			}
			return nil
		},
	}

	root.PersistentFlags().StringVar(&lang, "lang", "en", "Language: en or da")
	root.PersistentFlags().StringVar(&format, "format", "table", "Output format: table, json, csv")
	root.PersistentFlags().BoolVar(&envelope, "envelope", false, "emit the shared {source,kind,version,data,fetchedAt} envelope (supersedes --format)")

	client = dst.NewClient()

	root.AddCommand(
		newSubjectsCmd(),
		newTablesCmd(),
		newInfoCmd(),
		newDataCmd(),
		newSearchCmd(),
	)

	return root
}

// Execute is the entry point called from main.
func Execute(version string) {
	if err := newRootCmd(version).Execute(); err != nil {
		os.Exit(1)
	}
}
