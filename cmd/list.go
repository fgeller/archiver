package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/fgeller/archiver/internal/s3"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list [pattern]",
	Short: "List single-file backups",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		pattern := ""
		if len(args) > 0 {
			pattern = args[0]
		}

		s3Client, err := s3.New(cfg, cfg.SingleFile.S3Bucket, cfg.SingleFile.S3Region)
		if err != nil {
			return fmt.Errorf("failed to create S3 client: %w", err)
		}

		ctx := context.Background()
		files, err := s3Client.List(ctx, "")
		if err != nil {
			return fmt.Errorf("failed to list files: %w", err)
		}

		if len(files) == 0 {
			fmt.Println("No files found")
			return nil
		}

		fmt.Printf("%-40s %12s %s\n", "NAME", "SIZE", "MODIFIED")
		fmt.Println(strings.Repeat("-", 70))

		for _, f := range files {
			// Filter by pattern if provided
			if pattern != "" && !matchPattern(f.Key, pattern) {
				continue
			}
			fmt.Printf("%-40s %12s %s\n",
				truncate(f.Key, 40),
				formatSize(f.Size),
				f.LastModified.Format("2006-01-02 15:04"),
			)
		}

		return nil
	},
}

func matchPattern(name, pattern string) bool {
	// Simple wildcard matching
	if pattern == "*" {
		return true
	}
	if strings.HasPrefix(pattern, "*") && strings.HasSuffix(pattern, "*") {
		return strings.Contains(name, pattern[1:len(pattern)-1])
	}
	if strings.HasPrefix(pattern, "*") {
		return strings.HasSuffix(name, pattern[1:])
	}
	if strings.HasSuffix(pattern, "*") {
		return strings.HasPrefix(name, pattern[:len(pattern)-1])
	}
	return strings.Contains(name, pattern)
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

func formatSize(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)
	switch {
	case bytes >= GB:
		return fmt.Sprintf("%.1f GB", float64(bytes)/GB)
	case bytes >= MB:
		return fmt.Sprintf("%.1f MB", float64(bytes)/MB)
	case bytes >= KB:
		return fmt.Sprintf("%.1f KB", float64(bytes)/KB)
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

func init() {
	rootCmd.AddCommand(listCmd)
}
