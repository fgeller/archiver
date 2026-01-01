package cmd

import (
	"fmt"

	"github.com/fgeller/archiver/internal/notify"
	"github.com/spf13/cobra"
)

var testNotify bool

var notifyCmd = &cobra.Command{
	Use:   "notify",
	Short: "Notification management",
	RunE: func(cmd *cobra.Command, args []string) error {
		if testNotify {
			if err := notify.Send("Archiver", "Test notification - archiver is working!"); err != nil {
				return fmt.Errorf("failed to send notification: %w", err)
			}
			fmt.Println("Test notification sent")
			return nil
		}
		return cmd.Help()
	},
}

func init() {
	notifyCmd.Flags().BoolVar(&testNotify, "test", false, "send a test notification")
	rootCmd.AddCommand(notifyCmd)
}
