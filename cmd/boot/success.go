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

func NewSuccessCommand(config *specs.MacaroniCtlConfig) *cobra.Command {
	c := &cobra.Command{
		Use:   "success",
		Short: "Record the boot and promote the attempted kernel.",
		Long: `Record the running kernel as the last booted and promote
the kernel tried with "macaronictl boot attempt" as default.

$> macaronictl boot success

NOTE: This command must be executed on the running system.
`,
		Args: cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			Update(cmd, boot.ActionSuccess, "")
		},
	}

	return c
}
