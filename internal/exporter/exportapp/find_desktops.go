package exportapp

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func findDesktopFiles(
	binName string,
	shareDirs []string,
	excludes []string,
) (found []foundItem, icons []string, shareDir string, err error) {

	iconSet := make(map[string]struct{})

	for _, dir := range shareDirs {

		target := filepath.Join(dir, "applications")
		entries, err := os.ReadDir(target)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, nil, "", fmt.Errorf("failed to read dir %s: %w", target, err)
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
			f, err := os.Open(path)
			if err != nil {
				return nil, nil, "", fmt.Errorf("failed to open %s: %w", path, err)
			}
			matched, icons, err := inspectDesktopFile(binName, f)
			f.Close()
			if err != nil {
				return nil, nil, "", fmt.Errorf("failed to inspect %s: %w", path, err)
			}
			if !matched {
				continue
			}

			destination, err := filepath.Rel(dir, path)
			if err != nil {
				return nil, nil, "", err
			}
			found = append(found, foundItem{
				srcPath:     path,
				destRelPath: destination,
			})
			for _, icon := range icons {
				if _, ok := iconSet[icon]; !ok {
					iconSet[icon] = struct{}{}
				}
			}
		}
		if len(found) > 0 {
			shareDir = dir
			break
		}
	}
	icons = slices.Collect(maps.Keys(iconSet))

	return found, icons, shareDir, nil
}

func isExclude(n string, excludes []string) bool {
	for _, e := range excludes {
		if e != "" && strings.HasPrefix(n, e) {
			return true
		}
	}
	return false
}
