package exportapp

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func findIcons(searchPath string, icons []string) ([]foundItem, error) {

	canonicalIcons, absPathIcons := devideIcons(icons)

	foundCanonical, err := findCanonicalIcons(searchPath, canonicalIcons)
	if err != nil {
		return nil, err
	}

	foundAbs, err := findAbsPathIcons(absPathIcons)
	if err != nil {
		return nil, err
	}

	return append(foundCanonical, foundAbs...), nil
}

func devideIcons(icons []string) (canonicalIcons []string, absIcons []string) {

	for _, icon := range icons {
		if !filepath.IsAbs(icon) {
			canonicalIcons = append(canonicalIcons, icon)
		} else {
			absIcons = append(absIcons, icon)
		}
	}
	return canonicalIcons, absIcons
}

func findCanonicalIcons(searchPath string, icons []string) (found []foundItem, err error) {

	if len(icons) < 1 {
		return nil, nil
	}

	var quotedIcons []string
	for _, icon := range icons {
		quotedIcons = append(quotedIcons, regexp.QuoteMeta(icon))
	}
	pattern := fmt.Sprintf(`^(?i)(%s).*$`, strings.Join(quotedIcons, "|"))
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}

	for _, d := range []string{"icons/hicolor", "pixmaps"} {

		target := filepath.Join(searchPath, d)
		err := filepath.WalkDir(target, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				if errors.Is(err, os.ErrNotExist) {
					return nil
				}
				return err
			}
			if !d.IsDir() {
				submatches := re.FindStringSubmatch(d.Name())
				if len(submatches) > 1 {
					destination, err := filepath.Rel(searchPath, path)
					if err != nil {
						return err
					}
					found = append(found, foundItem{
						srcPath:     path,
						destRelPath: destination,
					})
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	return found, nil
}

func findAbsPathIcons(icons []string) ([]foundItem, error) {

	if len(icons) < 1 {
		return nil, nil
	}

	result := make([]foundItem, 0)

	for _, icon := range icons {
		if filepath.IsAbs(icon) {
			_, err := os.Stat(icon)
			if err != nil {
				if errors.Is(err, os.ErrNotExist) {
					continue
				}
				return nil, err
			}
			result = append(result, foundItem{
				srcPath:     icon,
				destRelPath: filepath.Join("pixmaps", CanonicalizeIconFileName(icon)),
			})
		}
	}
	return result, nil
}
