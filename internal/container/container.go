package container

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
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
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return "", nil
}

func HasApp(appName string) bool {
	if strings.ContainsAny(appName, `/`) {
		return false
	}
	path, err := exec.LookPath(appName)
	if err != nil {
		return false
	}
	if strings.HasPrefix(path, os.Getenv("HOME")) {
		return false
	}
	return true
}

func HasBin(binPath string) bool {
	if _, err := os.Stat(binPath); err != nil {
		return false
	}
	path := strings.TrimSpace(binPath)
	if strings.HasPrefix(path, os.Getenv("HOME")) {
		return false
	}
	return true
}

func RunHostCommand(ctx context.Context, stdOut, stdErr io.Writer, args ...string) error {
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
