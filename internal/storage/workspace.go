package storage

import (
	"fmt"
	"os"
)

func PrepareAppDir() error {
	cacheDir, err := AppCacheDir()
	if err != nil {
		return fmt.Errorf("failed to locate tbex cache dir: %w", err)
	}
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return fmt.Errorf("failed to create tbex cache dir: %w", err)
	}

	dataDir, err := AppDataDir()
	if err != nil {
		return fmt.Errorf("failed to locate tbex data dir: %w", err)
	}
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return fmt.Errorf("failed to create tbex data dir: %w", err)
	}
	return nil
}

func PrepareTempDir(contID string) (string, error) {
	appCacheDir, err := AppCacheDir()
	if err != nil {
		return "", fmt.Errorf("failed to locate tbex cache dir: %w", err)
	}
	tempDir, err := os.MkdirTemp(appCacheDir, contID+"-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir: %w", err)
	}
	return tempDir, nil
}

func PrepareDataDir(contID string) (string, error) {
	dir, err := ContDataDir(contID)
	if err != nil {
		return "", fmt.Errorf("failed to locate data dir: %w", err)
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create data dir: %w", err)
	}
	return dir, nil
}
