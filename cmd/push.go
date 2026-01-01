package cmd

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/fgeller/archiver/internal/crypto"
	"github.com/fgeller/archiver/internal/s3"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var pushCmd = &cobra.Command{
	Use:   "push <file>",
	Short: "Encrypt and upload a single file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		filePath := args[0]

		// Verify file exists
		info, err := os.Stat(filePath)
		if err != nil {
			return fmt.Errorf("file not found: %s", filePath)
		}
		if info.IsDir() {
			return fmt.Errorf("cannot push a directory: %s", filePath)
		}

		// Get password
		password, err := promptPassword("Enter GPG password: ")
		if err != nil {
			return err
		}
		confirm, err := promptPassword("Confirm password: ")
		if err != nil {
			return err
		}
		if password != confirm {
			return fmt.Errorf("passwords do not match")
		}

		// Create S3 client
		s3Client, err := s3.New(cfg, cfg.SingleFile.S3Bucket, cfg.SingleFile.S3Region)
		if err != nil {
			return fmt.Errorf("failed to create S3 client: %w", err)
		}

		// Determine S3 key (filename)
		filename := filepath.Base(filePath)
		s3Key := filename + ".gpg"

		// Check if file already exists
		ctx := context.Background()
		exists, err := s3Client.Exists(ctx, s3Key)
		if err != nil {
			return fmt.Errorf("failed to check for existing file: %w", err)
		}

		if exists {
			fmt.Printf("File '%s' already exists in S3.\n", s3Key)
			fmt.Print("Choose: [o]verwrite, [r]ename, [c]ancel: ")
			reader := bufio.NewReader(os.Stdin)
			choice, _ := reader.ReadString('\n')
			choice = strings.TrimSpace(strings.ToLower(choice))

			switch choice {
			case "o", "overwrite":
				// Continue with overwrite
			case "r", "rename":
				fmt.Print("Enter new filename: ")
				newName, _ := reader.ReadString('\n')
				newName = strings.TrimSpace(newName)
				if newName == "" {
					return fmt.Errorf("filename cannot be empty")
				}
				s3Key = newName
				if !strings.HasSuffix(s3Key, ".gpg") {
					s3Key += ".gpg"
				}
			default:
				fmt.Println("Cancelled")
				return nil
			}
		}

		// Create temp file for encrypted content
		tmpFile, err := os.CreateTemp("", "archiver-*.gpg")
		if err != nil {
			return fmt.Errorf("failed to create temp file: %w", err)
		}
		tmpPath := tmpFile.Name()
		tmpFile.Close()
		defer os.Remove(tmpPath)

		// Encrypt file
		fmt.Println("Encrypting...")
		if err := crypto.Encrypt(filePath, tmpPath, password); err != nil {
			return fmt.Errorf("encryption failed: %w", err)
		}

		// Upload to S3
		fmt.Println("Uploading...")
		encryptedFile, err := os.Open(tmpPath)
		if err != nil {
			return fmt.Errorf("failed to open encrypted file: %w", err)
		}
		defer encryptedFile.Close()

		if err := s3Client.Upload(ctx, s3Key, encryptedFile); err != nil {
			return fmt.Errorf("upload failed: %w", err)
		}

		fmt.Printf("Uploaded %s to s3://%s/%s\n", filename, cfg.SingleFile.S3Bucket, s3Key)
		return nil
	},
}

func promptPassword(prompt string) (string, error) {
	fmt.Print(prompt)
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return "", fmt.Errorf("failed to read password: %w", err)
	}
	return string(password), nil
}

func init() {
	rootCmd.AddCommand(pushCmd)
}
