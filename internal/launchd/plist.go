package launchd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"text/template"
)

const plistTemplate = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.archiver.agent</string>
    <key>ProgramArguments</key>
    <array>
        <string>{{.BinaryPath}}</string>
        <string>agent</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
    <key>StartCalendarInterval</key>
    <dict>
        <key>Hour</key>
        <integer>{{.Hour}}</integer>
        <key>Minute</key>
        <integer>{{.Minute}}</integer>
    </dict>
    <key>StandardOutPath</key>
    <string>/tmp/archiver.log</string>
    <key>StandardErrorPath</key>
    <string>/tmp/archiver.log</string>
</dict>
</plist>
`

type PlistConfig struct {
	BinaryPath string
	Hour       int
	Minute     int
}

func PlistPath() string {
	return filepath.Join(os.Getenv("HOME"), "Library", "LaunchAgents", "com.archiver.agent.plist")
}

func Generate(cfg PlistConfig) (string, error) {
	tmpl, err := template.New("plist").Parse(plistTemplate)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}

	var buf []byte
	w := &bytesWriter{buf: &buf}
	if err := tmpl.Execute(w, cfg); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return string(buf), nil
}

type bytesWriter struct {
	buf *[]byte
}

func (w *bytesWriter) Write(p []byte) (n int, err error) {
	*w.buf = append(*w.buf, p...)
	return len(p), nil
}

func Install(binaryPath string, hour, minute int) error {
	cfg := PlistConfig{
		BinaryPath: binaryPath,
		Hour:       hour,
		Minute:     minute,
	}

	content, err := Generate(cfg)
	if err != nil {
		return err
	}

	plistPath := PlistPath()
	dir := filepath.Dir(plistPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create LaunchAgents directory: %w", err)
	}

	if err := os.WriteFile(plistPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write plist: %w", err)
	}

	return nil
}

func Load() error {
	cmd := exec.Command("launchctl", "load", PlistPath())
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to load launchd agent: %w", err)
	}
	return nil
}

func Unload() error {
	cmd := exec.Command("launchctl", "unload", PlistPath())
	cmd.Run() // Ignore error if not loaded
	return nil
}

func IsInstalled() bool {
	_, err := os.Stat(PlistPath())
	return err == nil
}
