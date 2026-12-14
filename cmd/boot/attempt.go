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

func NewAttemptCommand(config *specs.MacaroniCtlConfig) *cobra.Command {
	c := &cobra.Command{
		Use:     "attempt <kernel|position|default>",
		Aliases: []string{"a"},
		Short:   "Try a kernel for the next boot.",
		Long: `Try a kernel only for the next boot. After the boot
use "macaronictl boot success" to promote the kernel as default.

$> macaronictl boot attempt kernel-vanilla-x86_64-6.12.8-macaroni

$> # Use the second entry of the menu.
$> macaronictl boot attempt 1
`,
		Args: cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			Update(cmd, boot.ActionAttempt, args[0])
		},
	}

	return c
}
