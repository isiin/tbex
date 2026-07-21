package container

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/isiin/tbex/internal/storage"
)

func IsInsideContainer() bool {
	var pathExists = func(path string) bool {
		if _, err := os.Stat(path); err == nil {
			return true
		}
		return false
	}
	ret := pathExists("/run/.containerenv") && pathExists("/run/.toolboxenv")
	return ret
}

func GetContainerName() (string, error) {
	file, err := os.Open("/run/.containerenv")
	if err != nil {
		return "", err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		kv := strings.SplitN(line, "=", 2)
		if len(kv) < 2 {
			continue
		}
		if kv[0] == "name" {
			return strings.Trim(kv[1], `"`), nil
		}
	}
	if err = scanner.Err(); err != nil {
		return "", err
	}
	return "", nil
}

func HasApp(binName string) bool {
	if strings.ContainsAny(binName, `/`) {
		return false
	}
	path, err := exec.LookPath(binName)
	if err != nil {
		return false
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return true
	}
	return !strings.HasPrefix(path, home)
}

func HasBin(binPath string) bool {
	info, err := os.Stat(binPath)
	if err != nil || info.IsDir() || info.Mode()&0111 == 0 {
		return false
	}
	path := strings.TrimSpace(binPath)
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return true
	}
	return !strings.HasPrefix(path, home)
}

func RunHostCommand(ctx context.Context, stdOut, stdErr io.Writer, args ...string) error {
	//nolint:gosec // Dynamic arguments are required to interact with the host via flatpak-spawn
	cmd := exec.CommandContext(ctx, "flatpak-spawn", append([]string{"--host"}, args...)...)
	cmd.Dir = "/"
	cmd.Stdout = stdOut
	cmd.Stderr = stdErr
	return cmd.Run()
}

func GetHostToolboxPath(ctx context.Context) (string, error) {
	var stdout bytes.Buffer

	if err := RunHostCommand(ctx, &stdout, nil, "sh", "-c", "command -v toolbox"); err != nil {
		return "", fmt.Errorf("failed to locate toolbox on host: %w", err)
	}

	path := strings.TrimSpace(stdout.String())
	if path == "" {
		// fallback to "toolbox"
		return "toolbox", nil
	}
	return path, nil
}

func RunHostUpdateDesktopDatabase(ctx context.Context, contID string, stdErr io.Writer) {
	dataDir, err := storage.ContDataDir(contID)
	if err != nil {
		return
	}
	targetDir := filepath.Join(dataDir, "applications")
	if err = RunHostCommand(ctx, nil, stdErr,
		"update-desktop-database", targetDir); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to update desktop database: %s\n", err)
	}
}
