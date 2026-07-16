package hostclean

import (
	"context"
	"fmt"
	"github.com/isiin/tbex/internal/manifest"
	"github.com/isiin/tbex/internal/storage"
	"os"
	"os/exec"
	"path/filepath"
)

type Param struct {
	ContID string
	Yes    bool
}

func Run(ctx context.Context, param Param) error {

	m, err := manifest.New()
	if err != nil {
		return err
	}

	items := m.GetItems(param.ContID)
	if len(items) == 0 {
		fmt.Println("Nothing to do")
		return nil
	}

	if !param.Yes {
		fmt.Printf("Are you sure you want to remove all exported items for %s? (y/N): ", param.ContID)
		var answer string
		fmt.Scanln(&answer)
		if answer != "y" && answer != "Y" {
			fmt.Println("Canceled")
			return nil
		}
	}

	// remove all exported files
	for k := range items {
		if err := items.RemoveItem(k); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to remove %s: %s\n", k, err)
		}
	}

	// update mimeinfo.cache
	// run update-desktop-database on host
	dataDir, err := storage.ContDataDir(param.ContID)
	if err != nil {
		return err
	}
	targetDir := filepath.Join(dataDir, "applications")
	cmd := exec.CommandContext(ctx, "update-desktop-database", targetDir)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to update desktop database : %w", err)
	}

	// save manifest
	delete(m.Containers, param.ContID)
	if err := manifest.Save(m); err != nil {
		return err
	}
	fmt.Printf("Successfully removed %s\n", param.ContID)
	return nil
}
