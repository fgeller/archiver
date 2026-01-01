package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Backup        BackupConfig        `yaml:"backup"`
	SingleFile    SingleFileConfig    `yaml:"single_file"`
	AWS           AWSConfig           `yaml:"aws"`
	Notifications NotificationsConfig `yaml:"notifications"`
}

type BackupConfig struct {
	S3Bucket       string   `yaml:"s3_bucket"`
	S3Region       string   `yaml:"s3_region"`
	ResticPassword string   `yaml:"restic_password"`
	Folders        []string `yaml:"folders"`
	Excludes       []string `yaml:"excludes,omitempty"`
}

type SingleFileConfig struct {
	S3Bucket string `yaml:"s3_bucket"`
	S3Region string `yaml:"s3_region"`
}

type AWSConfig struct {
	AccessKeyID     string `yaml:"access_key_id"`
	SecretAccessKey string `yaml:"secret_access_key"`
}

type NotificationsConfig struct {
	Enabled bool `yaml:"enabled"`
}

func DefaultPath() string {
	return filepath.Join(os.Getenv("HOME"), ".config", "archiver", "config.yaml")
}

func Load(path string) (*Config, error) {
	if path == "" {
		path = DefaultPath()
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &cfg, nil
}

func (c *Config) Save(path string) error {
	if path == "" {
		path = DefaultPath()
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

func (c *Config) Validate() error {
	if c.Backup.S3Bucket == "" {
		return fmt.Errorf("backup.s3_bucket is required")
	}
	if c.Backup.S3Region == "" {
		return fmt.Errorf("backup.s3_region is required")
	}
	if c.Backup.ResticPassword == "" {
		return fmt.Errorf("backup.restic_password is required")
	}
	if len(c.Backup.Folders) == 0 {
		return fmt.Errorf("backup.folders is required")
	}
	if c.SingleFile.S3Bucket == "" {
		return fmt.Errorf("single_file.s3_bucket is required")
	}
	if c.SingleFile.S3Region == "" {
		return fmt.Errorf("single_file.s3_region is required")
	}
	if c.AWS.AccessKeyID == "" {
		return fmt.Errorf("aws.access_key_id is required")
	}
	if c.AWS.SecretAccessKey == "" {
		return fmt.Errorf("aws.secret_access_key is required")
	}
	return nil
}

func (c *Config) ResticRepository() string {
	return fmt.Sprintf("s3:s3.%s.amazonaws.com/%s", c.Backup.S3Region, c.Backup.S3Bucket)
}
