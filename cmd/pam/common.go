/*
Copyright © 2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package cmdpam

import (
	"fmt"
	"os"

	"github.com/macaroni-os/macaronictl/pkg/logger"
	"github.com/macaroni-os/macaronictl/pkg/pam"

	"github.com/spf13/cobra"
)

const usesFlagHelp = `USE flags to enable (ex. pam_ssh) or disable (ex. -nullok).
Multiple flags could be separated by comma.`

// templatesDirs returns the templates directories from the flags of
// the command.
func templatesDirs(cmd *cobra.Command) []string {
	templatesDir, _ := cmd.Flags().GetString("pam-templates-dir")

	dirs := []string{pam.DefaultTemplatesDir}
	if templatesDir != "" {
		dirs = append(dirs, templatesDir)
	}
	return dirs
}

// newUses returns the USE flags defined in the templates directories
// and the USE flags with the defaults and the flags of the command.
func newUses(cmd *cobra.Command, dirs []string) (*pam.UsesDefinitions, pam.Uses, error) {
	defs, err := pam.LoadUsesDefinitions(dirs)
	if err != nil {
		return nil, nil, err
	}

	flags, _ := cmd.Flags().GetStringArray("use")
	uses, err := pam.NewUses(defs.Defaults(), flags)
	if err != nil {
		return nil, nil, err
	}

	for _, u := range defs.Unknown(uses) {
		logger.GetDefaultLogger().Warning(fmt.Sprintf(
			"USE flag %s is not defined in %s.", u, pam.UsesFile))
	}

	return defs, uses, nil
}

// newEngine creates the engine from the flags of the command.
func newEngine(cmd *cobra.Command, withUses bool) (*pam.Engine, error) {
	rootfs, _ := cmd.Flags().GetString("rootfs")
	dirs := templatesDirs(cmd)

	uses := pam.Uses{}
	if withUses {
		var err error
		_, uses, err = newUses(cmd, dirs)
		if err != nil {
			return nil, err
		}
	}

	return pam.NewEngine(rootfs, dirs, uses), nil
}

func printDiff(c *pam.FileCompare) {
	aurora := logger.GetDefaultLogger().Aurora
	fmt.Println(aurora.Bold(fmt.Sprintf("--- /etc/%s", c.File.Path)))
	fmt.Println(aurora.Bold(fmt.Sprintf("+++ %s", c.File.Template)))
	for _, l := range pam.Diff(c.Current, c.File.Content) {
		line := string(l.Op) + l.Text
		switch l.Op {
		case '-':
			fmt.Println(aurora.Red(line))
		case '+':
			fmt.Println(aurora.Green(line))
		default:
			fmt.Println(line)
		}
	}
}

func fatal(err error) {
	logger.GetDefaultLogger().Error("Error: " + err.Error())
	os.Exit(1)
}
