package crypto

import (
	"fmt"
	"io"
	"os"
	"os/exec"
)

func CheckInstalled() error {
	_, err := exec.LookPath("gpg")
	if err != nil {
		return fmt.Errorf("gpg not found. Install with: brew install gnupg")
	}
	return nil
}

func Encrypt(inputPath, outputPath, password string) error {
	if err := CheckInstalled(); err != nil {
		return err
	}

	cmd := exec.Command("gpg",
		"--symmetric",
		"--cipher-algo", "AES256",
		"--batch",
		"--yes",
		"--passphrase-fd", "0",
		"-o", outputPath,
		inputPath,
	)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("failed to create stdin pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start gpg: %w", err)
	}

	if _, err := io.WriteString(stdin, password); err != nil {
		return fmt.Errorf("failed to write password: %w", err)
	}
	stdin.Close()

	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("gpg encryption failed: %w", err)
	}

	return nil
}

func Decrypt(inputPath, outputPath, password string) error {
	if err := CheckInstalled(); err != nil {
		return err
	}

	cmd := exec.Command("gpg",
		"--decrypt",
		"--batch",
		"--yes",
		"--passphrase-fd", "0",
		"-o", outputPath,
		inputPath,
	)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("failed to create stdin pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start gpg: %w", err)
	}

	if _, err := io.WriteString(stdin, password); err != nil {
		return fmt.Errorf("failed to write password: %w", err)
	}
	stdin.Close()

	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("gpg decryption failed: %w", err)
	}

	return nil
}

func DecryptToWriter(inputPath string, password string, w io.Writer) error {
	if err := CheckInstalled(); err != nil {
		return err
	}

	cmd := exec.Command("gpg",
		"--decrypt",
		"--batch",
		"--passphrase-fd", "0",
		inputPath,
	)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("failed to create stdin pipe: %w", err)
	}

	cmd.Stdout = w
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start gpg: %w", err)
	}

	if _, err := io.WriteString(stdin, password); err != nil {
		return fmt.Errorf("failed to write password: %w", err)
	}
	stdin.Close()

	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("gpg decryption failed: %w", err)
	}

	return nil
}
