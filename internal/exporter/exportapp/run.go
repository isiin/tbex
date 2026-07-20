package exportapp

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
	ContID      string
	BinName     string
	ExtraFlags  string
	ExportLabel string
	ToolboxPath string
	Excludes    []string
}

type foundItem struct {
	srcPath     string
	destRelPath string
}

func Run(ctx context.Context, m *manifest.Manifest, param Param) (err error) {
	containerDataDirs := []string{"/usr/local/share", "/usr/share"}

	// Phase1. find
	// search desktop files
	foundDesktops, desktopIcons, shareDir, err := findDesktopFiles(
		param.BinName, containerDataDirs, param.Excludes)
	if err != nil {
		return err
	}

	if len(foundDesktops) < 1 {
		return fmt.Errorf("desktop file for %s not found", param.BinName)
	}

	// search icons
	foundIcons, err := findIcons(shareDir, desktopIcons)
	if err != nil {
		return err
	}

	// Phase2. exort to cache dir
	tempDir, err := storage.PrepareTempDir(param.ContID)
	if err != nil {
		return err
	}
	defer func() {
		if err == nil {
			err = os.RemoveAll(tempDir)
		}
	}()

	// export icons
	for _, found := range foundIcons {
		destPath := filepath.Join(tempDir, found.destRelPath)
		if err = fsutil.CopyFile(found.srcPath, destPath, 0644); err != nil {
			return err
		}
	}

	// export desktop files
	for _, found := range foundDesktops {
		destPath := filepath.Join(tempDir, found.destRelPath)
		if err = rewriteAndSaveDesktopFile(param, found.srcPath, destPath); err != nil {
			return err
		}
	}

	// Phase3. commit
	dataDir, err := storage.PrepareDataDir(param.ContID)
	if err != nil {
		return err
	}

	if err = ctx.Err(); err != nil {
		return err
	}

	// delete files by manifest
	if err = m.Containers.RemoveItem(param.ContID, param.BinName, fsutil.RemoveIfExists); err != nil {
		return err
	}

	// copy files to data dir from cache dir
	var destPaths []string
	for _, found := range append(foundDesktops, foundIcons...) {
		srcPath := filepath.Join(tempDir, found.destRelPath)
		destPath := filepath.Join(dataDir, found.destRelPath)
		if err = fsutil.CopyFile(srcPath, destPath, 0644); err != nil {
			return err
		}
		destPaths = append(destPaths, destPath)
	}

	// Save manifest
	m.Containers.AddItem(param.ContID, param.BinName, "app", destPaths)
	if err = m.Save(); err != nil {
		return err
	}

	// run update-desktop-database
	RunHostUpdateDesktopDatabase(ctx, param)

	return nil
}

func rewriteAndSaveDesktopFile(param Param, src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := fsutil.OpenNewFile(dst, 0644)
	if err != nil {
		return err
	}
	defer out.Close()

	if err = rewriteDesktopFile(param, in, out); err != nil {
		return err
	}
	return out.Close()
}

func RunHostUpdateDesktopDatabase(ctx context.Context, param Param) {
	dataDir, err := storage.ContDataDir(param.ContID)
	if err != nil {
		return
	}
	targetDir := filepath.Join(dataDir, "applications")
	if err = container.RunHostCommand(ctx, nil, os.Stderr,
		"update-desktop-database", targetDir); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to update desktop database: %s", err)
	}
}
