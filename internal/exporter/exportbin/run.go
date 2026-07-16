package exportbin

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/isiin/tbex/internal/manifest"
)

type Param struct {
	ContID      string
	BinPath     string
	ExportDir   string
	ExtraFlags  string
	Sudo        bool
	ToolboxPath string
}

func Run(ctx context.Context, m *manifest.Manifest, param Param) error {

	// check export directory
	exportDir := param.ExportDir
	if exportDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		exportDir = filepath.Join(home, ".local/bin")
	}
	if f, err := os.Stat(exportDir); err == nil {
		if !f.IsDir() {
			return fmt.Errorf("export path %s is not a directory", exportDir)
		}
	} else {
		return fmt.Errorf("export path %s is invalid: %w", exportDir, err)
	}

	// check targetPath
	targetPath := filepath.Join(exportDir, filepath.Base(param.BinPath))
	if _, err := os.Lstat(targetPath); err == nil {
		return fmt.Errorf("file %s already exists, please remove or unexport it", targetPath)
	} else {
		if !os.IsNotExist(err) {
			return fmt.Errorf("target path %s is invalid: %w", exportDir, err)
		}
	}

	// create a wrapper script from the template
	if err := createScript(param, targetPath); err != nil {
		return err
	}

	// save manifest
	m.Containers.AddItem(param.ContID, param.BinPath, "bin", []string{targetPath})
	if err := m.Save(); err != nil {
		return err
	}

	fmt.Printf("Successfully exported %s\n", param.BinPath)
	fmt.Printf("- %s\n", targetPath)

	return nil
}

func createScript(param Param, targetPath string) error {
	file, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0755)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := writeScript(param, file); err != nil {
		return err
	}

	return file.Close()
}
