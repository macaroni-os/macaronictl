/*
Copyright © 2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package cmdpam

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/macaroni-os/macaronictl/pkg/logger"
	"github.com/macaroni-os/macaronictl/pkg/pam"
	specs "github.com/macaroni-os/macaronictl/pkg/specs"

	tablewriter "github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
)

func NewBackupCommand(config *specs.MacaroniCtlConfig) *cobra.Command {
	c := &cobra.Command{
		Use:     "backup",
		Aliases: []string{"b"},
		Short:   "Show or restore the backups of the PAM configuration.",
		Long: `Show the backups of the PAM configuration available in
` + pam.BackupsDir + ` or restore a backup.

$> macaronictl pam backup

$> macaronictl pam backup --restore 20261212-153000

The current files are saved in a new backup before the restore.
`,
		Args: cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			log := logger.GetDefaultLogger()
			rootfs, _ := cmd.Flags().GetString("rootfs")
			restore, _ := cmd.Flags().GetString("restore")
			jsonOutput, _ := cmd.Flags().GetBool("json")

			if restore != "" {
				b, current, err := pam.RestoreBackup(rootfs, restore)
				if err != nil {
					if current != nil && !current.IsEmpty() {
						log.Warning(fmt.Sprintf("Current files saved in backup %s.", current.Date))
					}
					fatal(err)
				}
				if current == nil {
					log.InfoC(fmt.Sprintf("The files of backup %s are already in the system.", b.Date))
					return
				}
				log.InfoC(fmt.Sprintf("Backup %s restored. Previous files saved in backup %s.",
					b.Date, current.Date))
				return
			}

			backups, err := pam.ListBackups(rootfs)
			if err != nil {
				fatal(err)
			}
			if jsonOutput {
				data, err := json.Marshal(backups)
				if err != nil {
					fmt.Println(fmt.Errorf("Error on convert data to json: %s", err.Error()))
					os.Exit(1)
				}
				fmt.Println(string(data))
				return
			}

			if len(backups) == 0 {
				fmt.Println("No backups available.")
				return
			}

			table := tablewriter.NewWriter(os.Stdout)
			table.Header("Date", "Operation", "USE", "Saved Files", "Created Files")
			for _, b := range backups {
				table.Append([]string{
					b.Date,
					b.Manifest.Operation,
					strings.Join(b.Manifest.Uses, " "),
					strings.Join(b.Manifest.Files, "\n"),
					strings.Join(b.Manifest.Created, "\n"),
				})
			}
			table.Render()
		},
	}

	flags := c.Flags()
	flags.String("restore", "", "Restore the backup of the date in input.")
	flags.Bool("json", false, "JSON output")

	return c
}
