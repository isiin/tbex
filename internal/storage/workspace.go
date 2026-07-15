package storage

import (
	"os"
)

func PrepareCacheDir(contID string) (string, error) {
	dir, err := ContCacheDir(contID)
	if err != nil {
		return "", err
	}

	if err := os.RemoveAll(dir); err != nil {
		return "", err
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	return dir, nil
}

func PrepareDataDir(contID string) (string, error) {
	dir, err := ContDataDir(contID)
	if err != nil {
		return "", err
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	return dir, nil
}
