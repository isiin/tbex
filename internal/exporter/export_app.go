package exporter

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/isiin/tbex/internal/container"
	"github.com/isiin/tbex/internal/exporter/appcore"
	"github.com/isiin/tbex/internal/fsutil"
	"github.com/isiin/tbex/internal/manifest"
	"github.com/isiin/tbex/internal/storage"
)

type ExportAppParam struct {
	ContID      string
	BinName     string
	ExtraFlags  string
	ExportLabel string
	ToolboxPath string
	Excludes    []string
}

func (p ExportAppParam) validate() error {
	if strings.TrimSpace(p.ContID) == "" {
		return fmt.Errorf("container ID is required")
	}
	if strings.TrimSpace(p.BinName) == "" {
		return fmt.Errorf("bin name is required")
	}
	return nil
}

func ExportApp(ctx context.Context, m *manifest.Manifest, param ExportAppParam) (err error) {
	// validate parameter
	if err = param.validate(); err != nil {
		return err
	}

	// Phase1. find
	foundDesktops, foundIcons, err := findAppAssets(param)
	if err != nil {
		return err
	}

	// Phase2. export to cache dir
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
		destPath := filepath.Join(tempDir, found.DestRelPath)
		if err = fsutil.CopyFile(found.SrcPath, destPath, 0644); err != nil {
			return err
		}
	}

	// export desktop files
	for _, found := range foundDesktops {
		destPath := filepath.Join(tempDir, found.DestRelPath)
		if err = rewriteAndSaveDesktopFile(param, found.SrcPath, destPath); err != nil {
			return err
		}
	}

	// Phase3. commit
	dataDir, err := storage.PrepareDataDir(param.ContID)
	if err != nil {
		return err
	}

	// check cancel
	if err = ctx.Err(); err != nil {
		return err
	}

	// delete files from data dir by manifest
	if err = m.Containers.RemoveItem(param.ContID, param.BinName, fsutil.RemoveIfExists); err != nil {
		return err
	}

	// copy files to data dir from cache dir
	var destPaths []string
	for _, found := range append(foundDesktops, foundIcons...) {
		srcPath := filepath.Join(tempDir, found.DestRelPath)
		destPath := filepath.Join(dataDir, found.DestRelPath)
		if err = fsutil.CopyFile(srcPath, destPath, 0644); err != nil {
			return err
		}
		destPaths = append(destPaths, destPath)
	}

	// save manifest
	m.Containers.AddItem(param.ContID, param.BinName, "app", destPaths)
	if err = m.Save(); err != nil {
		return err
	}

	// run update-desktop-database
	container.RunHostUpdateDesktopDatabase(ctx, param.ContID, os.Stderr)

	// Update the timestamp on the top-level icon directory
	if err = fsutil.Touch(filepath.Join(dataDir, "icons")); err != nil {
		return err
	}

	return nil
}

func findAppAssets(param ExportAppParam) ([]appcore.FoundItem, []appcore.FoundItem, error) {
	// find desktop files
	containerDataDirs := []string{"/usr/local/share", "/usr/share"}
	foundDesktops, desktopIcons, desktopDataDir, err := appcore.FindDesktops(
		param.BinName, containerDataDirs, param.Excludes)
	if err != nil {
		return nil, nil, err
	}

	if len(foundDesktops) < 1 {
		return nil, nil, fmt.Errorf("desktop file for %s not found", param.BinName)
	}

	// find icon files
	foundIcons, err := appcore.FindIcons(desktopDataDir, desktopIcons)
	if err != nil {
		return nil, nil, err
	}
	return foundDesktops, foundIcons, nil
}

func rewriteAndSaveDesktopFile(param ExportAppParam, src, dst string) error {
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

	if err = appcore.RewriteDesktop(appcore.RewriteDesktopSpec{
		ContID:      param.ContID,
		BinName:     param.BinName,
		ExtraFlags:  param.ExtraFlags,
		ExportLabel: param.ExportLabel,
		ToolboxPath: param.ToolboxPath,
	}, in, out); err != nil {
		return err
	}
	return out.Close()
}
