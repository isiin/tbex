package exportapp

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupFileTree(t *testing.T, path string) string {
	t.Helper()

	root := t.TempDir()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("failed to open %s: %v", path, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		targetPath := filepath.Join(root, line)
		if strings.HasSuffix(line, string(os.PathSeparator)) {
			if err := os.MkdirAll(targetPath, 0755); err != nil {
				t.Fatalf("failed to create %s: %v", targetPath, err)
			}
		} else {
			parent := filepath.Dir(targetPath)
			if err := os.MkdirAll(parent, 0755); err != nil {
				t.Fatalf("failed to create %s: %v", parent, err)
			}
			f, err := os.Create(targetPath)
			if err != nil {
				t.Fatalf("failed to create %s: %v", targetPath, err)
			}
			f.Close()
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("failed to scan %s: %v", path, err)
	}
	return root
}
