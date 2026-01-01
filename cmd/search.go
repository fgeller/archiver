package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/fgeller/archiver/internal/s3"
	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search single-file backups by filename",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		query := strings.ToLower(args[0])

		s3Client, err := s3.New(cfg, cfg.SingleFile.S3Bucket, cfg.SingleFile.S3Region)
		if err != nil {
			return fmt.Errorf("failed to create S3 client: %w", err)
		}

		ctx := context.Background()
		files, err := s3Client.List(ctx, "")
		if err != nil {
			return fmt.Errorf("failed to list files: %w", err)
		}

		var matches []s3.FileInfo
		for _, f := range files {
			if strings.Contains(strings.ToLower(f.Key), query) {
				matches = append(matches, f)
			}
		}

		if len(matches) == 0 {
			fmt.Printf("No files matching '%s'\n", query)
			return nil
		}

		fmt.Printf("Found %d file(s) matching '%s':\n\n", len(matches), query)
		fmt.Printf("%-40s %12s %s\n", "NAME", "SIZE", "MODIFIED")
		fmt.Println(strings.Repeat("-", 70))

		for _, f := range matches {
			fmt.Printf("%-40s %12s %s\n",
				truncate(f.Key, 40),
				formatSize(f.Size),
				f.LastModified.Format("2006-01-02 15:04"),
			)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
}
