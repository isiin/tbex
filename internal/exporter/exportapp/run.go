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
	"github.com/isiin/tbex/internal/xdg"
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

func Run(ctx context.Context, param Param) error {

	// 1. find
	if err := ctx.Err(); err != nil {
		return err
	}

	// search desktop files
	foundDesktops, desktopIcons, shareDir, err := findDesktopFiles(param.BinName, xdg.SystemDataDirs, param.Excludes)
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
	cacheDir, err := storage.PrepareCacheDir(param.ContID)
	if err != nil {
		return err
	}

	// export icons to cache dir
	for _, found := range foundIcons {
		destPath := filepath.Join(cacheDir, found.destRelPath)
		if err := fsutil.CopyFile(found.srcPath, destPath); err != nil {
			return err
		}
	}

	// export desktop files to cache dir
	for _, found := range foundDesktops {
		destPath := filepath.Join(cacheDir, found.destRelPath)
		if err := rewriteAndSaveDesktopFile(param, found.srcPath, destPath); err != nil {
			return err
		}
	}

	// validate desktop files
	for _, found := range foundDesktops {
		destPath := filepath.Join(cacheDir, found.destRelPath)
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

	// Get manifest
	m, err := manifest.New()
	if err != nil {
		return err
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	// delete files by manifest
	items := m.GetItems(param.ContID)
	if err := items.RemoveItem(param.BinName); err != nil {
		return err
	}

	// copy files to data dir from cache dir
	var destPaths []string
	for _, found := range append(foundDesktops, foundIcons...) {
		srcPath := filepath.Join(cacheDir, found.destRelPath)
		destPath := filepath.Join(dataDir, found.destRelPath)
		if err := fsutil.CopyFile(srcPath, destPath); err != nil {
			return err
		}
		destPaths = append(destPaths, destPath)
	}

	// update mimeinfo.cache
	targetDir := filepath.Join(dataDir, "applications")
	if err := container.RunHostCommand(ctx, os.Stdout, os.Stderr,
		"update-desktop-database", targetDir); err != nil {
		return fmt.Errorf("failed to update desktop database: %w", err)
	}

	// Save manifest
	items[param.BinName] = &manifest.Item{
		Type:  "app",
		Files: destPaths,
	}
	if err := manifest.Save(m); err != nil {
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
