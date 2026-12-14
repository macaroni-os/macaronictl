/*
Copyright © 2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package cmdboot

import (
	"os"

	specs "github.com/macaroni-os/macaronictl/pkg/specs"

	"github.com/spf13/cobra"
)

func NewMicrocodeCommand(config *specs.MacaroniCtlConfig) *cobra.Command {
	c := &cobra.Command{
		Use:     "microcode",
		Aliases: []string{"m"},
		Short:   "Regenerate the CPU microcode image.",
		Long: `Regenerate the early CPU microcode image in the boot directories.

$> macaronictl boot microcode
`,
		Args: cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			dryRun, _ := cmd.Flags().GetBool("dry-run")

			cfg := newConfig(cmd)
			if err := cfg.Microcode(os.Stdout, dryRun); err != nil {
				fatal(err)
			}
		},
	}

	return c
}
