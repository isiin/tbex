package exportapp

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func findDesktopFiles(binName string, dataDirs, excludes []string,
) ([]foundItem, []string, string, error) {
	iconSet := make(map[string]struct{})

	for _, dir := range dataDirs {
		founds, err := scanDesktopDir(dir, binName, excludes, iconSet)
		if err != nil {
			return nil, nil, "", err
		}
		if len(founds) > 0 {
			icons := slices.Collect(maps.Keys(iconSet))
			return founds, icons, dir, err
		}
	}
	return nil, nil, "", nil
}

func scanDesktopDir(dataDir, binName string, excludes []string, iconSet map[string]struct{},
) ([]foundItem, error) {
	var founds []foundItem

	target := filepath.Join(dataDir, "applications")
	entries, err := os.ReadDir(target)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read dir %s: %w", target, err)
	}
	for _, ent := range entries {
		n := ent.Name()
		if ent.IsDir() || filepath.Ext(n) != ".desktop" {
			continue
		}
		if isExclude(n, excludes) {
			continue
		}
		path := filepath.Join(target, n)
		foundDesktop, foundIcons, inspectErr := inspect(dataDir, path, binName)
		if inspectErr != nil {
			return nil, inspectErr
		}
		if foundDesktop == nil {
			continue
		}
		founds = append(founds, *foundDesktop)
		for _, icon := range foundIcons {
			iconSet[icon] = struct{}{}
		}
	}
	return founds, nil
}

func inspect(searchBase, path, binName string) (*foundItem, []string, error) {
	var found *foundItem
	var foundIcons []string

	f, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open %s: %w", path, err)
	}
	defer f.Close()

	matched, foundIcons, insErr := inspectDesktopFile(binName, f)
	if insErr != nil {
		return nil, nil, fmt.Errorf("failed to inspect %s: %w", path, insErr)
	}
	if !matched {
		return nil, nil, nil
	}

	destination, relErr := filepath.Rel(searchBase, path)
	if relErr != nil {
		return nil, nil, relErr
	}
	found = &foundItem{
		srcPath:     path,
		destRelPath: destination,
	}
	return found, foundIcons, nil
}

func isExclude(n string, excludes []string) bool {
	for _, e := range excludes {
		if e != "" && strings.HasPrefix(n, e) {
			return true
		}
	}
	return false
}
