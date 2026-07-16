package exportbin

import (
	"context"
	"fmt"
	"github.com/isiin/tbex/internal/manifest"
	"os"
	"path/filepath"
)

type Param struct {
	ContID      string
	BinPath     string
	ExportPath  string
	ExtraFlags  string
	Sudo        bool
	ToolboxPath string
}

func Run(ctx context.Context, param Param) error {

	// check exportPath
	exportPath := param.ExportPath
	if exportPath == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		exportPath = filepath.Join(home, ".local/bin")
	}
	if f, err := os.Stat(exportPath); err == nil {
		if !f.IsDir() {
			return fmt.Errorf("export path %s is not a directory", exportPath)
		}
	} else {
		return fmt.Errorf("export path %s is invalid: %w", exportPath, err)
	}

	// check targetPath
	targetPath := filepath.Join(exportPath, filepath.Base(param.BinPath))
	if _, err := os.Lstat(targetPath); err == nil {
		return fmt.Errorf("file %s already exists, please unexport or rename it", targetPath)
	} else {
		if !os.IsNotExist(err) {
			return fmt.Errorf("target path %s is invalid: %w", exportPath, err)
		}
	}

	// create a wrapper script from the template
	if err := createScript(param, targetPath); err != nil {
		return err
	}

	// save manifest
	m, err := manifest.New()
	if err != nil {
		return err
	}
	items := m.GetItems(param.ContID)
	items[param.BinPath] = &manifest.Item{
		Type:  "bin",
		Files: []string{targetPath},
	}
	if err := manifest.Save(m); err != nil {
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
