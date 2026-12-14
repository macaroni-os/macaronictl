/*
Copyright © 2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package cmdpam

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/macaroni-os/macaronictl/pkg/pam"
	specs "github.com/macaroni-os/macaronictl/pkg/specs"

	tablewriter "github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
	"github.com/spf13/cobra"
)

func NewShowUsesCommand(config *specs.MacaroniCtlConfig) *cobra.Command {
	c := &cobra.Command{
		Use:     "show-uses",
		Aliases: []string{"uses"},
		Short:   "Show the USE flags available in the templates.",
		Long: `Show the USE flags and the variables defined in the file ` + pam.UsesFile + `
of the templates directories with their description and default value.
The option --use filters the USE flags to show.

$> macaronictl pam show-uses

$> macaronictl pam show-uses --use pam_ssh,nullok
`,
		Args: cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			filters, _ := cmd.Flags().GetStringArray("use")
			jsonOutput, _ := cmd.Flags().GetBool("json")

			defs, err := pam.LoadUsesDefinitions(templatesDirs(cmd))
			if err != nil {
				fatal(err)
			}

			selected := make(map[string]bool)
			for _, f := range filters {
				for _, name := range strings.FieldsFunc(f, func(r rune) bool {
					return r == ',' || r == ' ' || r == '\t'
				}) {
					if defs.Get(name) == nil {
						fatal(fmt.Errorf("USE flag %s is not defined in %s", name, pam.UsesFile))
					}
					selected[name] = true
				}
			}

			uses := []*pam.UseDefinition{}
			for _, u := range defs.Uses {
				if len(selected) == 0 || selected[u.Name] {
					uses = append(uses, u)
				}
			}

			if jsonOutput {
				data, err := json.Marshal(uses)
				if err != nil {
					fmt.Println(fmt.Errorf("Error on convert data to json: %s", err.Error()))
					os.Exit(1)
				}
				fmt.Println(string(data))
				return
			}

			if len(uses) == 0 {
				fmt.Println("No USE flags defined.")
			} else {
				table := tablewriter.NewTable(os.Stdout,
					tablewriter.WithRowAutoWrap(tw.WrapNormal),
					tablewriter.WithColumnWidths(tw.NewMapper[int, int]().Set(2, 60)),
				)
				table.Header("USE", "Default", "Description")
				for _, u := range uses {
					def := "no"
					if u.Default {
						def = "yes"
					}
					table.Append([]string{u.Name, def, u.Description})
				}
				table.Render()
			}

			// The variables are shown only without the filter of --use.
			if len(selected) > 0 || len(defs.Vars) == 0 {
				return
			}

			fmt.Println()
			table := tablewriter.NewTable(os.Stdout,
				tablewriter.WithRowAutoWrap(tw.WrapNormal),
				tablewriter.WithColumnWidths(tw.NewMapper[int, int]().Set(2, 60)),
			)
			table.Header("Variable", "Default", "Description")
			for _, v := range defs.Vars {
				def := ""
				if v.Default != nil {
					def = *v.Default
				}
				table.Append([]string{v.Name, def, v.Description})
			}
			table.Render()
		},
	}

	flags := c.Flags()
	flags.StringArrayP("use", "u", []string{},
		"Show only the USE flags in input. Multiple flags could be separated by comma.")
	flags.Bool("json", false, "JSON output")

	return c
}
