/*
Copyright © 2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package cmd

import (
	cmdboot "github.com/macaroni-os/macaronictl/cmd/boot"
	"github.com/macaroni-os/macaronictl/pkg/boot"
	specs "github.com/macaroni-os/macaronictl/pkg/specs"

	"github.com/spf13/cobra"
)

func bootCmdCommand(config *specs.MacaroniCtlConfig) *cobra.Command {
	var cmd = &cobra.Command{
		Use:   "boot",
		Short: "Manage the GRUB 2 boot menu using " + boot.ConfigFile + ".",
		Long: `Generate the GRUB 2 boot menu from the file ` + boot.ConfigFile + `
compatible with the ego boot-update configuration.

$> macaronictl boot update

$> macaronictl boot attempt kernel-vanilla-x86_64-6.12.8-macaroni

$> macaronictl boot success

When macaronictl is called as boot-update (for example through a symlink)
the arguments are passed to the boot command and the ego options are
supported:

$> boot-update --show-defaults
$> boot-update --show boot/timeout
$> boot-update --set-default kernel-vanilla-x86_64-6.12.8-macaroni
$> boot-update --check

NOTE: The symlink boot-update will be available only when ego will be
      replaced.
`,
		Args: cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			check, _ := cmd.Flags().GetBool("check")
			show, _ := cmd.Flags().GetString("show")
			showDefaults, _ := cmd.Flags().GetBool("show-defaults")
			showDefaultsAlias, _ := cmd.Flags().GetBool("showdefaults")
			setDefault, _ := cmd.Flags().GetString("set-default")

			// Options available for compatibility with ego boot-update.
			switch {
			case showDefaults || showDefaultsAlias:
				cmdboot.ShowDefaults(cmd)
			case show != "":
				cmdboot.Show(cmd, show)
			case check:
				cmdboot.Check(cmd)
			case setDefault != "":
				cmdboot.Update(cmd, boot.ActionSetDefault, setDefault)
			default:
				cmdboot.Update(cmd, boot.ActionUpdate, "")
			}
		},
	}

	// Define flags used by all subcommands.
	pflags := cmd.PersistentFlags()
	pflags.String("rootfs", "/",
		"Override the root filesystem of the target system. Set the ROOT env in alternative.")
	pflags.String("boot-conf", boot.ConfigFile,
		"Path of the boot configuration file (relative to the rootfs).")
	pflags.String("boot-conf-defaults", boot.DefaultsFile,
		"Path of the file with the default boot settings (relative to the rootfs).")
	pflags.String("device-shift", "", "Adjust the devices references in the format FROM,TO.")
	pflags.Bool("dry-run", false, "Show the boot menu without write the boot files.")

	flags := cmd.Flags()
	flags.Bool("check", false, "Validate the file "+boot.ConfigFile+".")
	flags.Bool("show-defaults", false, "Show the default boot settings.")
	flags.Bool("showdefaults", false, "Alias of --show-defaults.")
	flags.MarkHidden("showdefaults")
	flags.String("show", "", "Show the value of a setting in the format section/key.")
	flags.String("set-default", "", "Set the default kernel image.")

	cmd.AddCommand(
		cmdboot.NewUpdateCommand(config),
		cmdboot.NewAttemptCommand(config),
		cmdboot.NewSuccessCommand(config),
		cmdboot.NewSetDefaultCommand(config),
		cmdboot.NewShowCommand(config),
		cmdboot.NewCheckCommand(config),
		cmdboot.NewMicrocodeCommand(config),
	)

	return cmd
}
