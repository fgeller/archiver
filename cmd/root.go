package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/fgeller/archiver/internal/config"
	"github.com/spf13/cobra"
)

var (
	cfgFile string
	verbose bool
	cfg     *config.Config
)

var rootCmd = &cobra.Command{
	Use:   "archiver",
	Short: "macOS backup tool with restic and GPG",
	Long: `Archiver provides automated folder backups via restic to S3
and ad-hoc single file backups with GPG encryption.`,
	Version: "0.1.0",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Skip config loading for init and help commands
		if cmd.Name() == "init" || cmd.Name() == "help" || cmd.Name() == "completion" {
			return nil
		}

		var err error
		cfg, err = config.Load(cfgFile)
		if err != nil {
			if os.IsNotExist(err) {
				return fmt.Errorf("config not found. Run 'archiver init' to set up")
			}
			return fmt.Errorf("failed to load config: %w", err)
		}
		return nil
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	defaultConfig := filepath.Join(os.Getenv("HOME"), ".config", "archiver", "config.yaml")
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", defaultConfig, "config file path")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")
}
