package cmd

import (
	"fmt"

	"github.com/fgeller/archiver/internal/launchd"
	"github.com/fgeller/archiver/internal/state"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show backup status",
	RunE: func(cmd *cobra.Command, args []string) error {
		st, err := state.Load("")
		if err != nil {
			return fmt.Errorf("failed to load state: %w", err)
		}

		fmt.Println("Archiver Status")
		fmt.Println("===============")
		fmt.Println()

		if st.LastBackupDate == "" {
			fmt.Println("No backups recorded yet")
		} else {
			fmt.Printf("Last backup: %s\n", st.LastBackupTime)
			fmt.Printf("Status:      %s\n", st.LastBackupStatus)

			if st.IsBackupCurrent() {
				fmt.Println("\n✓ Backups are current")
			} else {
				fmt.Println("\n⚠ Backup is stale")
			}
		}

		fmt.Println()
		fmt.Println("Configuration")
		fmt.Println("-------------")
		fmt.Printf("Restic bucket:      %s\n", cfg.Backup.S3Bucket)
		fmt.Printf("Single-file bucket: %s\n", cfg.SingleFile.S3Bucket)
		fmt.Printf("Folders:            %v\n", cfg.Backup.Folders)
		if len(cfg.Backup.Excludes) > 0 {
			fmt.Printf("Excludes:           %v\n", cfg.Backup.Excludes)
		}
		fmt.Printf("Notifications:      %v\n", cfg.Notifications.Enabled)

		fmt.Println()
		fmt.Println("launchd Agent")
		fmt.Println("-------------")
		if launchd.IsInstalled() {
			fmt.Println("Status: installed")
			fmt.Printf("Plist:  %s\n", launchd.PlistPath())
		} else {
			fmt.Println("Status: not installed")
			fmt.Println("Run 'archiver init' to install")
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
