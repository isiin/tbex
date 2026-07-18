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
	if _, err := os.Stat(cacheDir); err != nil {
		if err := os.MkdirAll(cacheDir, 0755); err != nil {
			return fmt.Errorf("failed to create tbex cache dir: %w", err)
		}
	}

	dataDir, err := AppDataDir()
	if err != nil {
		return fmt.Errorf("failed to locate tbex data dir: %w", err)
	}
	if _, err := os.Stat(dataDir); err != nil {
		if err := os.MkdirAll(dataDir, 0755); err != nil {
			return fmt.Errorf("failed to create tbex data dir: %w", err)
		}
	}

	return nil
}

func PrepareCacheDir(contID string) (string, error) {
	dir, err := ContCacheDir(contID)
	if err != nil {
		return "", err
	}

	if err := os.RemoveAll(dir); err != nil {
		return "", err
	}

	if err := os.Mkdir(dir, 0755); err != nil {
		return "", err
	}

	return dir, nil
}

func PrepareDataDir(contID string) (string, error) {
	dir, err := ContDataDir(contID)
	if err != nil {
		return "", err
	}

	if err := os.Mkdir(dir, 0755); err != nil {
		return "", err
	}

	return dir, nil
}
