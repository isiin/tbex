package hostclean

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/isiin/tbex/internal/fsutil"
	"github.com/isiin/tbex/internal/manifest"
	"github.com/isiin/tbex/internal/storage"
)

type Param struct {
	ContID string
}

func Run(ctx context.Context, m *manifest.Manifest, param Param) error {

	// remove all exported files following manifest
	if err := m.Containers.RemoveItemAll(param.ContID, fsutil.RemoveIfExists); err != nil {
		return err
	}

	// save manifest
	if err := m.Save(); err != nil {
		return err
	}

	// run update-desktop-database
	runUpdateDesktopDatabase(ctx, param)

	return nil
}

func runUpdateDesktopDatabase(ctx context.Context, param Param) {
	dataDir, err := storage.ContDataDir(param.ContID)
	if err != nil {
		return
	}
	targetDir := filepath.Join(dataDir, "applications")
	cmd := exec.CommandContext(ctx, "update-desktop-database", targetDir)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to update desktop database: %s", err)
	}
}
