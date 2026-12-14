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

func NewUpdateCommand(config *specs.MacaroniCtlConfig) *cobra.Command {
	c := &cobra.Command{
		Use:     "update",
		Aliases: []string{"u"},
		Short:   "Regenerate the GRUB menu.",
		Long: `Regenerate the GRUB menu from the file ` + boot.ConfigFile + `.

$> macaronictl boot update

$> # Just show the menu entries without write the boot files.
$> macaronictl boot update --dry-run
`,
		Args: cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			Update(cmd, boot.ActionUpdate, "")
		},
	}

	return c
}
