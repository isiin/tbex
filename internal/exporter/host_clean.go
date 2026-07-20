package exporter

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

func HostClean(ctx context.Context, m *manifest.Manifest, contID string) error {
	// check cancel
	if err := ctx.Err(); err != nil {
		return err
	}

	// remove all exported files following manifest
	if err := m.Containers.RemoveItemAll(contID, fsutil.RemoveIfExists); err != nil {
		return err
	}

	// save manifest
	if err := m.Save(); err != nil {
		return err
	}

	// run update-desktop-database
	runUpdateDesktopDatabase(ctx, contID)

	return nil
}

func runUpdateDesktopDatabase(ctx context.Context, contID string) {
	dataDir, err := storage.ContDataDir(contID)
	if err != nil {
		return
	}
	targetDir := filepath.Join(dataDir, "applications")
	cmd := exec.CommandContext(ctx, "update-desktop-database", targetDir)
	cmd.Stderr = os.Stderr
	if err = cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to update desktop database: %s\n", err)
	}
}
