package appcore

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func FindDesktops(binName string, dataDirs, excludes []string,
) ([]FoundItem, []string, string, error) {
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
) ([]FoundItem, error) {
	var founds []FoundItem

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

func inspect(searchBase, path, binName string) (*FoundItem, []string, error) {
	var found *FoundItem
	var foundIcons []string

	f, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open %s: %w", path, err)
	}
	defer f.Close()

	matched, foundIcons, insErr := InspectDesktop(binName, f)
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
	found = &FoundItem{
		SrcPath:     path,
		DestRelPath: destination,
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
