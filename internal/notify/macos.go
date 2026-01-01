package notify

import (
	"fmt"
	"os/exec"
)

func Send(title, message string) error {
	script := fmt.Sprintf(`display notification %q with title %q`, message, title)
	cmd := exec.Command("osascript", "-e", script)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to send notification: %w", err)
	}
	return nil
}

func BackupComplete() error {
	return Send("Archiver", "Backup complete")
}

func BackupFailed(err error) error {
	return Send("Archiver", fmt.Sprintf("Backup failed: %v", err))
}

func BackupsUpToDate() error {
	return Send("Archiver", "Backups up to date")
}
