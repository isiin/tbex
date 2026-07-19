package unexport

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/isiin/tbex/internal/container"
	"github.com/isiin/tbex/internal/fsutil"
	"github.com/isiin/tbex/internal/manifest"
	"github.com/isiin/tbex/internal/storage"
)

type Param struct {
	ContID string
	Key    string
	Type   string
}

func Run(ctx context.Context, m *manifest.Manifest, param Param) error {

	// remove exported files following manifest
	if err := m.Containers.RemoveItem(param.ContID, param.Key, fsutil.RemoveIfExists); err != nil {
		return err
	}

	// save manifest
	if err := m.Save(); err != nil {
		return err
	}

	// run update-desktop-database
	if param.Type == "app" {
		RunHostUpdateDesktopDatabase(ctx, param)
	}

	return nil
}

func RunHostUpdateDesktopDatabase(ctx context.Context, param Param) {
	dataDir, err := storage.ContDataDir(param.ContID)
	if err != nil {
		return
	}
	targetDir := filepath.Join(dataDir, "applications")
	if err := container.RunHostCommand(ctx, nil, os.Stderr,
		"update-desktop-database", targetDir); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to update desktop database: %s", err)
	}

}
