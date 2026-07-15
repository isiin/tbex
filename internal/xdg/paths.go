package xdg

import (
	"fmt"
	"os"
	"path/filepath"
)

var SystemDataDirs = []string{
	"/usr/local/share",
	"/usr/share",
}

const (
	ApplicationsDir = "applications"
	IconsDir        = "icons"
	PixmapsDir      = "pixmaps"
)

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
