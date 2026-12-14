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

const varsFlagHelp = `Variable available in the templates in the format key=value
(ex. motd=/etc/motd.local). Repeat the option for every variable.`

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

// newVars returns the variables with the defaults of the templates
// directories and the variables of the command.
func newVars(cmd *cobra.Command, defs *pam.UsesDefinitions) (pam.Vars, error) {
	flags, _ := cmd.Flags().GetStringArray("var")
	vars, err := pam.NewVars(defs.DefaultVars(), flags)
	if err != nil {
		return nil, err
	}

	for _, v := range defs.UnknownVars(vars) {
		logger.GetDefaultLogger().Warning(fmt.Sprintf(
			"Variable %s is not defined in %s.", v, pam.UsesFile))
	}

	return vars, nil
}

// newEngine creates the engine from the flags of the command.
func newEngine(cmd *cobra.Command, withUses bool) (*pam.Engine, error) {
	rootfs, _ := cmd.Flags().GetString("rootfs")
	dirs := templatesDirs(cmd)

	uses := pam.Uses{}
	vars := pam.Vars{}
	if withUses {
		defs, u, err := newUses(cmd, dirs)
		if err != nil {
			return nil, err
		}
		uses = u

		vars, err = newVars(cmd, defs)
		if err != nil {
			return nil, err
		}
	}

	engine := pam.NewEngine(rootfs, dirs, uses)
	engine.Vars = vars

	return engine, nil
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
