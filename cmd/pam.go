/*
Copyright © 2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/

package cmd

import (
	cmdpam "github.com/macaroni-os/macaronictl/cmd/pam"
	"github.com/macaroni-os/macaronictl/pkg/pam"
	specs "github.com/macaroni-os/macaronictl/pkg/specs"
	"github.com/spf13/cobra"
)

func pamCmdCommand(config *specs.MacaroniCtlConfig) *cobra.Command {
	var cmd = &cobra.Command{
		Use:   "pam",
		Short: "Manage the PAM configuration files of the system.",
		Long: `Generate the PAM configuration files under /etc from the templates
and the USE flags in input, following the setup of Gentoo pambase.

The templates are read from the directory ` + pam.DefaultTemplatesDir + `
and from the directory of the option --pam-templates-dir. A template
of --pam-templates-dir overrides the default template with the same path.

A template <path>.tmpl generates the file /etc/<path> (for example
pam.d/system-auth.tmpl generates /etc/pam.d/system-auth). The files
with extension .inc contain the definitions shared by the templates.

The USE flags available and their defaults are defined in the file
` + pam.UsesFile + ` of the templates directories (see "macaronictl pam show-uses").

The option --var key=value defines a variable available in the templates
with {{ var "key" }} (it fails if the variable is not defined) or
{{ .Vars.key }}. The function {{ hasVar "key" }} checks if the variable
is defined. The variables could be described in ` + pam.UsesFile + ` with
an optional default value.
`,
	}

	// Define flags used by all subcommands.
	pflags := cmd.PersistentFlags()
	pflags.String("rootfs", "/", "Override the root filesystem of the target system.")
	pflags.String("pam-templates-dir", "",
		"Additional directory with the PAM templates.")

	cmd.AddCommand(
		cmdpam.NewCompareCommand(config),
		cmdpam.NewApplyCommand(config),
		cmdpam.NewCleanupCommand(config),
		cmdpam.NewBackupCommand(config),
		cmdpam.NewShowUsesCommand(config),
	)

	return cmd
}
