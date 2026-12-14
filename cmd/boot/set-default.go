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

func NewSetDefaultCommand(config *specs.MacaroniCtlConfig) *cobra.Command {
	c := &cobra.Command{
		Use:     "set-default <kernel|position>",
		Aliases: []string{"sd"},
		Short:   "Set the default kernel of the menu.",
		Long: `Set the default kernel of the GRUB menu.

$> macaronictl boot set-default kernel-vanilla-x86_64-6.12.8-macaroni
`,
		Args: cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			Update(cmd, boot.ActionSetDefault, args[0])
		},
	}

	return c
}
