package cmd

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/fgeller/archiver/internal/backup"
	"github.com/fgeller/archiver/internal/config"
	"github.com/fgeller/archiver/internal/launchd"
	"github.com/fgeller/archiver/internal/notify"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Interactive setup wizard",
	Long: `Run the interactive setup wizard to configure archiver.

This will:
1. Create the config directory
2. Prompt for AWS credentials, S3 buckets, restic password, and folders
3. Write the config file
4. Initialize the restic repository
5. Install the launchd agent
6. Run a test backup and notification`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Archiver Setup Wizard")
		fmt.Println("=====================")
		fmt.Println()

		// Check dependencies
		if _, err := exec.LookPath("restic"); err != nil {
			return fmt.Errorf("restic not found. Install with: brew install restic")
		}
		if _, err := exec.LookPath("gpg"); err != nil {
			return fmt.Errorf("gpg not found. Install with: brew install gnupg")
		}

		reader := bufio.NewReader(os.Stdin)

		// Check if config already exists
		existingCfg, err := config.Load("")
		if err == nil {
			// Config exists - ask user what to do
			fmt.Printf("Existing configuration found at %s\n", config.DefaultPath())
			fmt.Println()
			fmt.Println("Options:")
			fmt.Println("  1. Use existing config and continue setup (e.g., retry restic init)")
			fmt.Println("  2. Start fresh with new configuration")
			fmt.Println()
			choice := prompt(reader, "Choose [1/2]: ")

			if choice == "1" {
				fmt.Println()
				fmt.Println("Using existing configuration...")
				return continueSetup(reader, existingCfg)
			}
			fmt.Println()
			fmt.Println("Starting fresh configuration...")
			fmt.Println()
		}

		// AWS credentials
		fmt.Println("AWS Configuration")
		fmt.Println("-----------------")
		accessKey := prompt(reader, "AWS Access Key ID: ")
		secretKey, err := promptPasswordInit("AWS Secret Access Key: ")
		if err != nil {
			return err
		}

		fmt.Println()
		fmt.Println("S3 Buckets")
		fmt.Println("----------")
		backupBucket := prompt(reader, "Restic backup bucket: ")
		backupRegion := promptDefault(reader, "Restic backup region", "us-east-1")
		singleFileBucket := promptDefault(reader, "Single-file backup bucket", backupBucket+"-files")
		singleFileRegion := promptDefault(reader, "Single-file backup region", backupRegion)

		fmt.Println()
		fmt.Println("Restic Configuration")
		fmt.Println("--------------------")
		resticPassword, err := promptPasswordInit("Restic repository password: ")
		if err != nil {
			return err
		}
		confirmPassword, err := promptPasswordInit("Confirm password: ")
		if err != nil {
			return err
		}
		if resticPassword != confirmPassword {
			return fmt.Errorf("passwords do not match")
		}

		fmt.Println()
		fmt.Println("Folders to Backup")
		fmt.Println("-----------------")
		fmt.Println("Enter folders to backup (one per line, empty line to finish):")
		var folders []string
		for {
			folder := prompt(reader, "> ")
			if folder == "" {
				break
			}
			// Expand ~ if present
			if strings.HasPrefix(folder, "~/") {
				folder = filepath.Join(os.Getenv("HOME"), folder[2:])
			}
			// Verify folder exists
			if _, err := os.Stat(folder); os.IsNotExist(err) {
				fmt.Printf("Warning: %s does not exist\n", folder)
			}
			folders = append(folders, folder)
		}
		if len(folders) == 0 {
			return fmt.Errorf("at least one folder is required")
		}

		fmt.Println()
		fmt.Println("Exclude Patterns (optional)")
		fmt.Println("---------------------------")
		fmt.Println("Enter patterns to exclude (one per line, empty line to finish):")
		var excludes []string
		for {
			exclude := prompt(reader, "> ")
			if exclude == "" {
				break
			}
			excludes = append(excludes, exclude)
		}

		fmt.Println()
		enableNotifications := promptYesNo(reader, "Enable notifications?", true)

		// Build config
		newCfg := &config.Config{
			Backup: config.BackupConfig{
				S3Bucket:       backupBucket,
				S3Region:       backupRegion,
				ResticPassword: resticPassword,
				Folders:        folders,
				Excludes:       excludes,
			},
			SingleFile: config.SingleFileConfig{
				S3Bucket: singleFileBucket,
				S3Region: singleFileRegion,
			},
			AWS: config.AWSConfig{
				AccessKeyID:     accessKey,
				SecretAccessKey: secretKey,
			},
			Notifications: config.NotificationsConfig{
				Enabled: enableNotifications,
			},
		}

		// Validate config
		if err := newCfg.Validate(); err != nil {
			return fmt.Errorf("invalid configuration: %w", err)
		}

		// Save config
		fmt.Println()
		fmt.Println("Saving configuration...")
		if err := newCfg.Save(""); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}
		fmt.Printf("Config saved to %s\n", config.DefaultPath())

		// Initialize restic repo
		fmt.Println()
		fmt.Println("Initializing restic repository...")
		restic := backup.New(newCfg)
		if err := restic.InitRepo(); err != nil {
			return fmt.Errorf("failed to initialize restic repository: %w", err)
		}
		fmt.Println("Repository initialized")

		// Install launchd agent
		fmt.Println()
		fmt.Println("Installing launchd agent...")
		binaryPath, err := os.Executable()
		if err != nil {
			binaryPath = "archiver" // Fallback
		}
		if err := launchd.Unload(); err != nil {
			// Ignore unload errors
		}
		if err := launchd.Install(binaryPath, 9, 0); err != nil {
			return fmt.Errorf("failed to install launchd agent: %w", err)
		}
		if err := launchd.Load(); err != nil {
			fmt.Printf("Warning: failed to load launchd agent: %v\n", err)
			fmt.Println("You may need to log out and log back in")
		} else {
			fmt.Println("launchd agent installed and loaded")
		}
		fmt.Printf("Plist: %s\n", launchd.PlistPath())

		// Test notification
		if enableNotifications {
			fmt.Println()
			fmt.Println("Sending test notification...")
			if err := notify.Send("Archiver", "Setup complete! Archiver is now configured."); err != nil {
				fmt.Printf("Warning: notification failed: %v\n", err)
			} else {
				fmt.Println("Test notification sent")
			}
		}

		// Offer to run first backup
		fmt.Println()
		if promptYesNo(reader, "Run first backup now?", true) {
			fmt.Println()
			fmt.Println("Running backup...")
			if err := restic.Backup(); err != nil {
				return fmt.Errorf("backup failed: %w", err)
			}
			fmt.Println("Backup completed successfully!")
		}

		fmt.Println()
		fmt.Println("Setup complete!")
		fmt.Println()
		fmt.Println("Commands:")
		fmt.Println("  archiver status    - Check backup status")
		fmt.Println("  archiver agent     - Run backup (automatic via launchd)")
		fmt.Println("  archiver push      - Upload encrypted file")
		fmt.Println("  archiver list      - List uploaded files")
		fmt.Println("  archiver pull      - Download and decrypt file")
		fmt.Println("  archiver restic    - Run restic commands")

		return nil
	},
}

func prompt(reader *bufio.Reader, message string) string {
	fmt.Print(message)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

func promptDefault(reader *bufio.Reader, message, defaultVal string) string {
	fmt.Printf("%s [%s]: ", message, defaultVal)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	if input == "" {
		return defaultVal
	}
	return input
}

func promptPasswordInit(message string) (string, error) {
	fmt.Print(message)
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return "", fmt.Errorf("failed to read password: %w", err)
	}
	return string(password), nil
}

func promptYesNo(reader *bufio.Reader, message string, defaultYes bool) bool {
	defaultStr := "Y/n"
	if !defaultYes {
		defaultStr = "y/N"
	}
	fmt.Printf("%s [%s]: ", message, defaultStr)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(strings.ToLower(input))
	if input == "" {
		return defaultYes
	}
	return input == "y" || input == "yes"
}

// continueSetup continues the setup process from restic initialization onwards
// using an existing configuration
func continueSetup(reader *bufio.Reader, cfg *config.Config) error {
	// Initialize restic repo
	fmt.Println()
	fmt.Println("Initializing restic repository...")
	restic := backup.New(cfg)
	if err := restic.InitRepo(); err != nil {
		return fmt.Errorf("failed to initialize restic repository: %w", err)
	}
	fmt.Println("Repository initialized")

	// Install launchd agent
	fmt.Println()
	fmt.Println("Installing launchd agent...")
	binaryPath, err := os.Executable()
	if err != nil {
		binaryPath = "archiver" // Fallback
	}
	if err := launchd.Unload(); err != nil {
		// Ignore unload errors
	}
	if err := launchd.Install(binaryPath, 9, 0); err != nil {
		return fmt.Errorf("failed to install launchd agent: %w", err)
	}
	if err := launchd.Load(); err != nil {
		fmt.Printf("Warning: failed to load launchd agent: %v\n", err)
		fmt.Println("You may need to log out and log back in")
	} else {
		fmt.Println("launchd agent installed and loaded")
	}
	fmt.Printf("Plist: %s\n", launchd.PlistPath())

	// Test notification
	if cfg.Notifications.Enabled {
		fmt.Println()
		fmt.Println("Sending test notification...")
		if err := notify.Send("Archiver", "Setup complete! Archiver is now configured."); err != nil {
			fmt.Printf("Warning: notification failed: %v\n", err)
		} else {
			fmt.Println("Test notification sent")
		}
	}

	// Offer to run first backup
	fmt.Println()
	if promptYesNo(reader, "Run first backup now?", true) {
		fmt.Println()
		fmt.Println("Running backup...")
		if err := restic.Backup(); err != nil {
			return fmt.Errorf("backup failed: %w", err)
		}
		fmt.Println("Backup completed successfully!")
	}

	fmt.Println()
	fmt.Println("Setup complete!")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  archiver status    - Check backup status")
	fmt.Println("  archiver agent     - Run backup (automatic via launchd)")
	fmt.Println("  archiver push      - Upload encrypted file")
	fmt.Println("  archiver list      - List uploaded files")
	fmt.Println("  archiver pull      - Download and decrypt file")
	fmt.Println("  archiver restic    - Run restic commands")

	return nil
}

func init() {
	rootCmd.AddCommand(initCmd)
}
