package storage

import (
	"github.com/isiin/tbex/internal/xdg"
	"path/filepath"
)

func AppCacheDir() (string, error) {
	return joinPath(xdg.UserCacheDir, "tbex")
}

func AppDataDir() (string, error) {
	return joinPath(xdg.UserDataDir, "tbex")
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
