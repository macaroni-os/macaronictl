/*
Copyright © 2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package cmdboot

import (
	"github.com/macaroni-os/macaronictl/pkg/boot"
	specs "github.com/macaroni-os/macaronictl/pkg/specs"

	"github.com/spf13/cobra"
)

func NewShowCommand(config *specs.MacaroniCtlConfig) *cobra.Command {
	c := &cobra.Command{
		Use:     "show [section/key]",
		Aliases: []string{"s"},
		Short:   "Show the boot settings.",
		Long: `Show the value of a setting of ` + boot.ConfigFile + ` or
the default boot settings.

$> macaronictl boot show boot/timeout

$> macaronictl boot show --defaults
`,
		Args: cobra.MaximumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			defaults, _ := cmd.Flags().GetBool("defaults")

			if defaults || len(args) == 0 {
				ShowDefaults(cmd)
			} else {
				Show(cmd, args[0])
			}
		},
	}

	flags := c.Flags()
	flags.Bool("defaults", false, "Show the default boot settings.")

	return c
}
