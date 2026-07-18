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
	Excludes    []string
	ExtraFlags  string
	ExportLabel string
	ToolboxPath string
}

type foundItem struct {
	srcPath     string
	destRelPath string
}

func Run(ctx context.Context, m *manifest.Manifest, param Param) (err error) {

	// 1. find
	if err := ctx.Err(); err != nil {
		return err
	}

	// search desktop files
	foundDesktops, desktopIcons, shareDir, err := findDesktopFiles(
		param.BinName, storage.ContainerDataDirs, param.Excludes)
	if err != nil {
		return err
	}

	if len(foundDesktops) < 1 {
		fmt.Printf("desktop file for %s not found\n", param.BinName)
		return nil
	}

	// search icons
	foundIcons, err := findIcons(shareDir, desktopIcons)
	if err != nil {
		return err
	}

	// 2. exort
	tempDir, err := storage.PrepareTempDir(param.ContID)
	if err != nil {
		return err
	}
	defer func() {
		if err == nil {
			os.RemoveAll(tempDir)
		}
	}()

	// export icons to cache dir
	for _, found := range foundIcons {
		destPath := filepath.Join(tempDir, found.destRelPath)
		if err := fsutil.CopyFile(found.srcPath, destPath); err != nil {
			return err
		}
	}

	// export desktop files to cache dir
	for _, found := range foundDesktops {
		destPath := filepath.Join(tempDir, found.destRelPath)
		if err := rewriteAndSaveDesktopFile(param, found.srcPath, destPath); err != nil {
			return err
		}
	}

	// validate desktop files
	for _, found := range foundDesktops {
		destPath := filepath.Join(tempDir, found.destRelPath)
		if err := container.RunHostCommand(ctx, nil, os.Stderr,
			"desktop-file-validate", destPath); err != nil {
			return fmt.Errorf("failed to validate desktop file: %w", err)
		}
	}

	// 3. commit
	dataDir, err := storage.PrepareDataDir(param.ContID)
	if err != nil {
		return err
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	// delete files by manifest
	if err := m.Containers.RemoveItem(param.ContID, param.BinName, fsutil.RemoveIfExists); err != nil {
		return err
	}

	// copy files to data dir from cache dir
	var destPaths []string
	for _, found := range append(foundDesktops, foundIcons...) {
		srcPath := filepath.Join(tempDir, found.destRelPath)
		destPath := filepath.Join(dataDir, found.destRelPath)
		if err := fsutil.CopyFile(srcPath, destPath); err != nil {
			return err
		}
		destPaths = append(destPaths, destPath)
	}

	// update mimeinfo.cache
	targetDir := filepath.Join(dataDir, "applications")
	if err := container.RunHostCommand(ctx, nil, os.Stderr,
		"update-desktop-database", targetDir); err != nil {
		return fmt.Errorf("failed to update desktop database: %w", err)
	}

	// Save manifest
	m.Containers.AddItem(param.ContID, param.BinName, "app", destPaths)
	if err := m.Save(); err != nil {
		return err
	}

	fmt.Printf("Successfully exported %s\n", param.BinName)
	for _, d := range destPaths {
		fmt.Printf("- %s\n", d)
	}

	return nil

}

func rewriteAndSaveDesktopFile(param Param, src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := fsutil.OpenNewFile(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if err := rewriteDesktopFile(param, in, out); err != nil {
		return err
	}
	return out.Close()
}
