package cmd

import (
	"github.com/fgeller/archiver/internal/backup"
	"github.com/spf13/cobra"
)

var resticCmd = &cobra.Command{
	Use:                "restic [args...]",
	Short:              "Pass-through to restic with auto-injected credentials",
	Long:               `Execute restic commands with AWS credentials and restic password automatically injected from config.`,
	DisableFlagParsing: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		restic := backup.New(cfg)
		return restic.RunCommand(args)
	},
}

func init() {
	rootCmd.AddCommand(resticCmd)
}
