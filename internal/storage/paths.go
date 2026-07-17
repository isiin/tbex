package storage

import (
	"fmt"
	"os"
	"path/filepath"
)

var ContainerDataDirs = []string{
	"/usr/local/share",
	"/usr/share",
}

func UserCacheDir() (string, error) {
	return os.UserCacheDir()
}

func UserDataDir() (string, error) {
	if dataHome := os.Getenv("XDG_DATA_HOME"); dataHome != "" {
		return dataHome, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get $HOME: %w", err)
	}
	return filepath.Join(home, ".local", "share"), nil
}

func AppCacheDir() (string, error) {
	return joinPath(UserCacheDir, "tbex")
}

func AppDataDir() (string, error) {
	return joinPath(UserDataDir, "tbex")
}

func ContCacheDir(contID string) (string, error) {
	return joinPath(AppCacheDir, contID)
}

func ContDataDir(contID string) (string, error) {
	return joinPath(AppDataDir, contID)
}

func ManifestPath() (string, error) {
	return joinPath(AppDataDir, "manifest.json")
}

func joinPath(baseFunc func() (string, error), elem ...string) (string, error) {
	base, err := baseFunc()
	if err != nil {
		return "", err
	}
	return filepath.Join(append([]string{base}, elem...)...), nil
}
