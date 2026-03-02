package fixer

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type Rollback struct {
	backupDir string
}

func NewRollback() (*Rollback, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	backupDir := filepath.Join(homeDir, ".whyflaky", "backups")
	if err := os.MkdirAll(backupDir, 0750); err != nil {
		return nil, fmt.Errorf("failed to create backup directory: %w", err)
	}

	return &Rollback{
		backupDir: backupDir,
	}, nil
}

func (r *Rollback) CreateBackup(filePath string) error {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	backupPath := r.getBackupPath(filePath)

	if err := os.WriteFile(backupPath, content, 0600); err != nil {
		return fmt.Errorf("failed to create backup: %w", err)
	}

	return nil
}

func (r *Rollback) Restore(filePath string) error {
	backupPath := r.getBackupPath(filePath)

	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		return fmt.Errorf("no backup found for %s", filePath)
	}

	content, err := os.ReadFile(backupPath)
	if err != nil {
		return fmt.Errorf("failed to read backup: %w", err)
	}

	if err := os.WriteFile(filePath, content, 0600); err != nil {
		return fmt.Errorf("failed to restore file: %w", err)
	}

	return nil
}

func (r *Rollback) CleanupBackup(filePath string) error {
	backupPath := r.getBackupPath(filePath)

	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		return nil
	}

	return os.Remove(backupPath)
}

func (r *Rollback) getBackupPath(filePath string) string {
	base := filepath.Base(filePath)
	timestamp := time.Now().Format("20060102_150405")
	backupName := fmt.Sprintf("%s.%s.backup", base, timestamp)

	return filepath.Join(r.backupDir, backupName)
}

func (r *Rollback) ListBackups() ([]string, error) {
	entries, err := os.ReadDir(r.backupDir)
	if err != nil {
		return nil, err
	}

	var backups []string
	for _, entry := range entries {
		if !entry.IsDir() {
			backups = append(backups, entry.Name())
		}
	}

	return backups, nil
}

func (r *Rollback) CleanupOldBackups(maxAge time.Duration) error {
	entries, err := os.ReadDir(r.backupDir)
	if err != nil {
		return err
	}

	now := time.Now()

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		if now.Sub(info.ModTime()) > maxAge {
			backupPath := filepath.Join(r.backupDir, entry.Name())
			_ = os.Remove(backupPath)
		}
	}

	return nil
}
