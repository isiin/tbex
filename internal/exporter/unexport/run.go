package unexport

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/isiin/tbex/internal/container"
	"github.com/isiin/tbex/internal/manifest"
	"github.com/isiin/tbex/internal/storage"
)

type Param struct {
	ContID string
	Key    string
}

func Run(ctx context.Context, param Param) error {

	m, err := manifest.New()
	if err != nil {
		return err
	}

	items := m.GetItems(param.ContID)
	item, ok := items[param.Key]
	if !ok {
		fmt.Println("Nothing to do")
		return nil
	}

	// remove exported files
	if err := items.RemoveItem(param.Key); err != nil {
		return err
	}

	// update mimeinfo.cache
	if item.Type == "app" {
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

	// save manifest
	if len(m.GetItems(param.ContID)) == 0 {
		delete(m.Containers, param.ContID)
	}
	if err := manifest.Save(m); err != nil {
		return err
	}
	fmt.Printf("Successfully removed %s\n", param.Key)
	return nil
}
