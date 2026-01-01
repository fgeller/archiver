package cmd

import (
	"fmt"

	"github.com/fgeller/archiver/internal/backup"
	"github.com/fgeller/archiver/internal/notify"
	"github.com/fgeller/archiver/internal/state"
	"github.com/spf13/cobra"
)

var agentCmd = &cobra.Command{
	Use:   "agent",
	Short: "Run backup check (via launchd)",
	Long: `Run backup agent check. This command is typically triggered by launchd
on login, wake, and daily at the configured time.

The agent will:
1. Check if a backup has already been completed today
2. If not, run a restic backup
3. Send a notification (max once per day)`,
	RunE: func(cmd *cobra.Command, args []string) error {
		st, err := state.Load("")
		if err != nil {
			return fmt.Errorf("failed to load state: %w", err)
		}

		// Check if backup is already current
		if st.IsBackupCurrent() {
			if verbose {
				fmt.Println("Backup is already current for today")
			}
			// Notify once per day that backups are up to date
			if cfg.Notifications.Enabled && !st.WasNotifiedToday() {
				if err := notify.BackupsUpToDate(); err != nil {
					fmt.Printf("Warning: failed to send notification: %v\n", err)
				}
				st.RecordNotification()
				st.Save("")
			}
			return nil
		}

		// Need to run backup
		if verbose {
			fmt.Println("Running backup...")
		}

		restic := backup.New(cfg)

		// Initialize repo if needed
		if err := restic.InitRepo(); err != nil {
			st.RecordBackupFailure()
			st.Save("")
			if cfg.Notifications.Enabled {
				notify.BackupFailed(err)
			}
			return fmt.Errorf("failed to initialize repository: %w", err)
		}

		// Run backup
		if err := restic.Backup(); err != nil {
			st.RecordBackupFailure()
			st.Save("")
			if cfg.Notifications.Enabled {
				notify.BackupFailed(err)
			}
			return fmt.Errorf("backup failed: %w", err)
		}

		// Record success
		st.RecordBackupSuccess()
		if cfg.Notifications.Enabled {
			if err := notify.BackupComplete(); err != nil {
				fmt.Printf("Warning: failed to send notification: %v\n", err)
			}
			st.RecordNotification()
		}

		if err := st.Save(""); err != nil {
			return fmt.Errorf("failed to save state: %w", err)
		}

		if verbose {
			fmt.Println("Backup completed successfully")
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(agentCmd)
}
