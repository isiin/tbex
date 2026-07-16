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
}

func Run(ctx context.Context, m *manifest.Manifest, param Param) error {

	item, ok := m.Containers.GetItems(param.ContID)[param.Key]
	if !ok {
		fmt.Println("Nothing to do")
		return nil
	}
	itemType := item.Type

	// remove exported files following manifest
	if err := m.Containers.RemoveItem(param.ContID, param.Key, fsutil.RemoveIfExists); err != nil {
		return err
	}

	// save manifest
	if err := m.Save(); err != nil {
		return err
	}

	// update mimeinfo.cache
	if itemType == "app" {
		dataDir, err := storage.PrepareDataDir(param.ContID)
		if err != nil {
			return err
		}
		targetDir := filepath.Join(dataDir, "applications")
		if err := container.RunHostCommand(ctx, os.Stdout, os.Stderr,
			"update-desktop-database", targetDir); err != nil {
			return fmt.Errorf("failed to update desktop database: %w", err)
		}

	}

	fmt.Printf("Successfully removed %s\n", param.Key)
	return nil
}
