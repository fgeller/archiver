package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/fgeller/archiver/internal/crypto"
	"github.com/fgeller/archiver/internal/s3"
	"github.com/spf13/cobra"
)

var pullVersion string

var pullCmd = &cobra.Command{
	Use:   "pull <file> [destination]",
	Short: "Download and decrypt a file",
	Args:  cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		s3Key := args[0]
		if !strings.HasSuffix(s3Key, ".gpg") {
			s3Key += ".gpg"
		}

		// Determine destination
		dest := "."
		if len(args) > 1 {
			dest = args[1]
		}

		// If dest is a directory, use the original filename
		destInfo, err := os.Stat(dest)
		if err == nil && destInfo.IsDir() {
			// Remove .gpg extension for output filename
			filename := strings.TrimSuffix(filepath.Base(s3Key), ".gpg")
			dest = filepath.Join(dest, filename)
		} else if os.IsNotExist(err) {
			// dest doesn't exist, use it as filename
		} else if err != nil {
			return fmt.Errorf("failed to check destination: %w", err)
		}

		// Get password
		password, err := promptPassword("Enter GPG password: ")
		if err != nil {
			return err
		}

		// Create S3 client
		s3Client, err := s3.New(cfg, cfg.SingleFile.S3Bucket, cfg.SingleFile.S3Region)
		if err != nil {
			return fmt.Errorf("failed to create S3 client: %w", err)
		}

		ctx := context.Background()

		// Download from S3
		fmt.Println("Downloading...")
		body, err := s3Client.Download(ctx, s3Key, pullVersion)
		if err != nil {
			return fmt.Errorf("download failed: %w", err)
		}
		defer body.Close()

		// Create temp file for encrypted content
		tmpFile, err := os.CreateTemp("", "archiver-*.gpg")
		if err != nil {
			return fmt.Errorf("failed to create temp file: %w", err)
		}
		tmpPath := tmpFile.Name()
		defer os.Remove(tmpPath)

		if _, err := io.Copy(tmpFile, body); err != nil {
			tmpFile.Close()
			return fmt.Errorf("failed to save downloaded file: %w", err)
		}
		tmpFile.Close()

		// Decrypt
		fmt.Println("Decrypting...")
		if err := crypto.Decrypt(tmpPath, dest, password); err != nil {
			return fmt.Errorf("decryption failed: %w", err)
		}

		fmt.Printf("Downloaded and decrypted to %s\n", dest)
		return nil
	},
}

func init() {
	pullCmd.Flags().StringVar(&pullVersion, "version", "", "specific version ID to download")
	rootCmd.AddCommand(pullCmd)
}
