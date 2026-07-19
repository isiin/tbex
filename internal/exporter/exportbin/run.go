package exportbin

import (
	"context"
	"os"

	"github.com/isiin/tbex/internal/manifest"
)

type Param struct {
	ContID      string
	BinPath     string
	TargetPath  string
	ExtraFlags  string
	Sudo        bool
	ToolboxPath string
}

func Run(ctx context.Context, m *manifest.Manifest, param Param) error {

	// create a wrapper script from the template
	if err := createScript(param); err != nil {
		return err
	}

	// save manifest
	m.Containers.AddItem(param.ContID, param.BinPath, "bin", []string{param.TargetPath})
	if err := m.Save(); err != nil {
		return err
	}

	return nil
}

func createScript(param Param) error {
	file, err := os.OpenFile(param.TargetPath, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0755)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := writeScript(param, file); err != nil {
		return err
	}

	return file.Close()
}
