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

func NewCheckCommand(config *specs.MacaroniCtlConfig) *cobra.Command {
	c := &cobra.Command{
		Use:     "check",
		Aliases: []string{"c"},
		Short:   "Validate the boot configuration.",
		Long: `Validate the file ` + boot.ConfigFile + `.

$> macaronictl boot check
`,
		Args: cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			Check(cmd)
		},
	}

	return c
}
