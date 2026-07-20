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
	ToolboxPath string
	Sudo        bool
}

func Run(_ context.Context, m *manifest.Manifest, param Param) error {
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
	//nolint:gosec // The generated wrapper script requires execution permissions
	file, err := os.OpenFile(param.TargetPath, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0700)
	if err != nil {
		return err
	}
	defer file.Close()

	if err = writeScript(param, file); err != nil {
		return err
	}

	return file.Close()
}
