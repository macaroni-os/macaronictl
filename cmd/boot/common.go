/*
Copyright © 2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package cmdboot

import (
	"fmt"
	"os"
	"strings"

	"github.com/macaroni-os/macaronictl/pkg/boot"
	"github.com/macaroni-os/macaronictl/pkg/logger"

	"github.com/spf13/cobra"
)

// newConfig loads the boot configuration of the rootfs defined
// by the flags of the command or by the ROOT env and the
// configuration files defined by the flags of the command.
func newConfig(cmd *cobra.Command) *boot.Config {
	rootfs, _ := cmd.Flags().GetString("rootfs")
	if !cmd.Flags().Changed("rootfs") && os.Getenv("ROOT") != "" {
		rootfs = os.Getenv("ROOT")
	}

	configFile, _ := cmd.Flags().GetString("boot-conf")
	defaultsFile, _ := cmd.Flags().GetString("boot-conf-defaults")

	cfg, err := boot.LoadConfig(rootfs, configFile, defaultsFile)
	if err != nil {
		fatal(err)
	}
	return cfg
}

// Update regenerates the GRUB menu and executes the action in input.
func Update(cmd *cobra.Command, action, identifier string) {
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	deviceShift, _ := cmd.Flags().GetString("device-shift")

	cfg := newConfig(cmd)
	err := cfg.Update(os.Stdout, boot.Options{
		DryRun:      dryRun,
		DeviceShift: deviceShift,
		Action:      action,
		Identifier:  identifier,
	})
	if err != nil {
		fatal(err)
	}
}

// ShowDefaults prints the default boot settings.
func ShowDefaults(cmd *cobra.Command) {
	cfg := newConfig(cmd)
	if err := cfg.ShowDefaults(os.Stdout); err != nil {
		fatal(err)
	}
}

// Show prints the value of the setting in the format section/key.
func Show(cmd *cobra.Command, setting string) {
	section, key, ok := strings.Cut(setting, "/")
	if !ok || section == "" || key == "" {
		fatal(fmt.Errorf("Invalid setting %s. Expected section/key.", setting))
	}

	cfg := newConfig(cmd)
	fmt.Println(cfg.Get(section, key))
}

// Check validates the boot configuration.
func Check(cmd *cobra.Command) {
	newConfig(cmd)
	logger.GetDefaultLogger().InfoC(":check_mark: Boot configuration is valid.")
}

func fatal(err error) {
	logger.GetDefaultLogger().Error("Error: " + err.Error())
	os.Exit(1)
}
