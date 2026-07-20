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

func findIcons(dataDir string, icons []string) ([]foundItem, error) {
	canonicalIcons, absPathIcons := devideIcons(icons)

	foundCanonical, err := findCanonicalIcons(dataDir, canonicalIcons)
	if err != nil {
		return nil, err
	}

	foundAbs, err := findAbsPathIcons(absPathIcons)
	if err != nil {
		return nil, err
	}

	return append(foundCanonical, foundAbs...), nil
}

func devideIcons(icons []string) ([]string, []string) {
	var canonicalIcons []string
	var absIcons []string
	for _, icon := range icons {
		if !filepath.IsAbs(icon) {
			canonicalIcons = append(canonicalIcons, icon)
		} else {
			absIcons = append(absIcons, icon)
		}
	}
	return canonicalIcons, absIcons
}

func findCanonicalIcons(dataDir string, icons []string) ([]foundItem, error) {
	var founds []foundItem
	if len(icons) < 1 {
		return nil, nil
	}

	re, err := newIconPattern(icons)
	if err != nil {
		return nil, err
	}

	for _, d := range []string{"icons/hicolor", "pixmaps"} {
		result, scanErr := scanIconDir(dataDir, d, re)
		if scanErr != nil {
			return nil, scanErr
		}
		founds = append(founds, result...)
	}

	return founds, nil
}

func newIconPattern(icons []string) (*regexp.Regexp, error) {
	var quotedIcons []string
	for _, icon := range icons {
		quotedIcons = append(quotedIcons, regexp.QuoteMeta(icon))
	}
	pattern := fmt.Sprintf(`^(?i)(%s).*$`, strings.Join(quotedIcons, "|"))
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	return re, err
}

func scanIconDir(dataDir, subDir string, re *regexp.Regexp) ([]foundItem, error) {
	var founds []foundItem

	target := filepath.Join(dataDir, subDir)
	walkErr := filepath.WalkDir(target, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil
			}
			return err
		}
		if !d.IsDir() {
			submatches := re.FindStringSubmatch(d.Name())
			if len(submatches) > 1 {
				destination, relErr := filepath.Rel(dataDir, path)
				if relErr != nil {
					return relErr
				}
				founds = append(founds, foundItem{
					srcPath:     path,
					destRelPath: destination,
				})
			}
		}
		return nil
	})
	if walkErr != nil {
		return nil, walkErr
	}
	return founds, nil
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
