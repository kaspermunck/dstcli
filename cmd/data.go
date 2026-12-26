package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/kaspermunck/dstcli/dst"
	"github.com/spf13/cobra"
)

func newDataCmd() *cobra.Command {
	var varFlags []string
	var allPeriods bool

	cmd := &cobra.Command{
		Use:   "data <table-id>",
		Short: "Fetch data from a table",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			tableID := args[0]

			// Preflight: fetch table metadata to validate variables and auto-wildcard eliminable ones.
			info, err := client.TableInfo(lang, tableID)
			if err != nil {
				return fmt.Errorf("fetching table info: %w", err)
			}

			// Parse --var flags into a map: CODE → []string values.
			userVars := make(map[string][]string)
			for _, v := range varFlags {
				parts := strings.SplitN(v, "=", 2)
				if len(parts) != 2 {
					return fmt.Errorf("invalid --var %q: expected CODE=val1,val2", v)
				}
				code := strings.ToUpper(strings.TrimSpace(parts[0]))
				rawVals := strings.Split(parts[1], ",")
				values := make([]string, 0, len(rawVals))
				for _, val := range rawVals {
					val = strings.TrimSpace(val)
					if val == "" {
						return fmt.Errorf("invalid --var %q: empty value", v)
					}
					values = append(values, val)
				}
				userVars[code] = values
			}

			// Build variable filters.
			variables, err := buildVariables(info, userVars, allPeriods)
			if err != nil {
				return err
			}

			req := dst.DataRequest{
				Table:     tableID,
				Format:    "JSONSTAT",
				Lang:      lang,
				Variables: variables,
			}

			resp, err := client.Data(req)
			if err != nil {
				return err
			}

			if format == "json" {
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(resp)
			}

			ds, err := resp.Dataset.Parse()
			if err != nil {
				return fmt.Errorf("parsing response: %w", err)
			}
			return printData(ds)
		},
	}

	cmd.Flags().StringArrayVar(&varFlags, "var", nil, "Variable filter: CODE=val1,val2 (repeatable)")
	cmd.Flags().BoolVar(&allPeriods, "all-periods", false, "Select all time periods")
	return cmd
}

// buildVariables constructs VariableFilters from user input and table metadata.
// For variables not specified by the user:
//   - time variable + --all-periods → wildcard "*"
//   - eliminable variables → wildcard "*"
//   - required variables not specified → error
func buildVariables(info *dst.TableInfo, userVars map[string][]string, allPeriods bool) ([]dst.VariableFilter, error) {
	// Validate user-supplied codes against actual variable IDs.
	validCodes := make(map[string]bool, len(info.Variables))
	for _, v := range info.Variables {
		validCodes[strings.ToUpper(v.ID)] = true
	}
	for code := range userVars {
		if !validCodes[code] {
			return nil, fmt.Errorf("unknown variable %q for table %s; run 'dstcli info %s' to see valid variables", code, info.ID, info.ID)
		}
	}

	var variables []dst.VariableFilter
	for _, v := range info.Variables {
		code := strings.ToUpper(v.ID)
		if vals, ok := userVars[code]; ok {
			variables = append(variables, dst.VariableFilter{Code: v.ID, Values: vals})
		} else if v.Time && allPeriods {
			variables = append(variables, dst.VariableFilter{Code: v.ID, Values: []string{"*"}})
		} else if v.Elimination {
			// Auto-wildcard: select all values for eliminable variables.
			variables = append(variables, dst.VariableFilter{Code: v.ID, Values: []string{"*"}})
		} else if !v.Time {
			// Non-eliminable, non-time variable not specified → require it.
			return nil, fmt.Errorf(
				"variable %q (%s) is required; run 'dstcli info %s' and specify with --var %s=<value>",
				v.ID, v.Text, info.ID, v.ID,
			)
		} else {
			// Time variable without --all-periods → require it.
			return nil, fmt.Errorf(
				"time variable %q not specified; add --all-periods or --var %s=<period> (see 'dstcli info %s')",
				v.ID, v.ID, info.ID,
			)
		}
	}
	return variables, nil
}

func printData(ds *dst.Dataset) error {
	if envelope {
		return dst.WriteEnvelope(os.Stdout, "Data", ds)
	}
	if format == "json" {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(ds)
	}
	headers, rows, err := dst.FlattenDataset(*ds)
	if err != nil {
		return fmt.Errorf("parsing response: %w", err)
	}
	if format == "csv" {
		return dst.WriteCSV(os.Stdout, headers, rows)
	}
	dst.WriteTable(os.Stdout, headers, rows)
	return nil
}
