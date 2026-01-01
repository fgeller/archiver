package backup

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/fgeller/archiver/internal/config"
)

type Restic struct {
	cfg        *config.Config
	binaryPath string
}

// Common locations where restic might be installed
var resticSearchPaths = []string{
	"/opt/homebrew/bin/restic",
	"/usr/local/bin/restic",
	"/usr/bin/restic",
}

func New(cfg *config.Config) *Restic {
	return &Restic{cfg: cfg, binaryPath: findResticBinary()}
}

func findResticBinary() string {
	// First try PATH
	if path, err := exec.LookPath("restic"); err == nil {
		return path
	}
	// Fall back to common locations
	for _, path := range resticSearchPaths {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return "restic" // will fail later with helpful error
}

func (r *Restic) env() []string {
	return []string{
		fmt.Sprintf("AWS_ACCESS_KEY_ID=%s", r.cfg.AWS.AccessKeyID),
		fmt.Sprintf("AWS_SECRET_ACCESS_KEY=%s", r.cfg.AWS.SecretAccessKey),
		fmt.Sprintf("RESTIC_PASSWORD=%s", r.cfg.Backup.ResticPassword),
		fmt.Sprintf("RESTIC_REPOSITORY=%s", r.cfg.ResticRepository()),
	}
}

func (r *Restic) CheckInstalled() error {
	if _, err := os.Stat(r.binaryPath); err != nil {
		return fmt.Errorf("restic not found at %s. Install with: brew install restic", r.binaryPath)
	}
	return nil
}

func (r *Restic) run(args ...string) (string, error) {
	cmd := exec.Command(r.binaryPath, args...)
	cmd.Env = append(os.Environ(), r.env()...)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("restic %s failed: %w\n%s", strings.Join(args, " "), err, stderr.String())
	}
	return stdout.String(), nil
}

func (r *Restic) InitRepo() error {
	// Check if repo already exists
	_, err := r.run("snapshots", "--json")
	if err == nil {
		return nil // repo already initialized
	}

	_, err = r.run("init")
	if err != nil {
		return fmt.Errorf("failed to initialize repository: %w", err)
	}
	return nil
}

func (r *Restic) Backup() error {
	if err := r.CheckInstalled(); err != nil {
		return err
	}

	// Build backup command args
	args := []string{"backup"}

	// Add excludes
	for _, exclude := range r.cfg.Backup.Excludes {
		args = append(args, "--exclude", exclude)
	}

	// Expand ~ in folder paths and add them
	for _, folder := range r.cfg.Backup.Folders {
		expanded := expandPath(folder)
		args = append(args, expanded)
	}

	_, err := r.run(args...)
	return err
}

func (r *Restic) RunCommand(args []string) error {
	if err := r.CheckInstalled(); err != nil {
		return err
	}

	cmd := exec.Command(r.binaryPath, args...)
	cmd.Env = append(os.Environ(), r.env()...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func expandPath(path string) string {
	if strings.HasPrefix(path, "~/") {
		home := os.Getenv("HOME")
		return home + path[1:]
	}
	return path
}
