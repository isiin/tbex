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
	Yes    bool
}

func Run(ctx context.Context, m *manifest.Manifest, param Param) error {

	if len(m.Containers.GetItems(param.ContID)) == 0 {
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

	// remove all exported files following manifest
	if err := m.Containers.RemoveItemAll(param.ContID, fsutil.RemoveIfExists); err != nil {
		return nil
	}

	// save manifest
	if err := m.Save(); err != nil {
		return err
	}

	// update mimeinfo.cache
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

	fmt.Printf("Successfully removed %s\n", param.ContID)
	return nil
}
