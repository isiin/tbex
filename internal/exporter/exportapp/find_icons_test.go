package exportapp

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_FindCanonicalIcons(t *testing.T) {
	assert := assert.New(t)

	root := setupFileTree(t, "testdata/filesystem/icon-tree.txt")
	var tp = func(path string) string {
		return filepath.Join(root, path)
	}

	tests := []struct {
		name       string
		searchPath string
		icons      []string
		expected   []foundItem
	}{
		{
			name:       "find firefox icon by prefix",
			searchPath: tp("/usr/share"),
			icons:      []string{"firefox"},
			expected: []foundItem{
				{
					srcPath:     tp("/usr/share/icons/hicolor/16x16/apps/firefox.png"),
					destRelPath: "icons/hicolor/16x16/apps/firefox.png",
				},
				{
					srcPath:     tp("/usr/share/icons/hicolor/22x22/apps/firefox.png"),
					destRelPath: "icons/hicolor/22x22/apps/firefox.png",
				},
				{
					srcPath:     tp("/usr/share/icons/hicolor/24x24/apps/firefox.png"),
					destRelPath: "icons/hicolor/24x24/apps/firefox.png",
				},
				{
					srcPath:     tp("/usr/share/icons/hicolor/256x256/apps/firefox.png"),
					destRelPath: "icons/hicolor/256x256/apps/firefox.png",
				},
				{
					srcPath:     tp("/usr/share/icons/hicolor/32x32/apps/firefox.png"),
					destRelPath: "icons/hicolor/32x32/apps/firefox.png",
				},
				{
					srcPath:     tp("/usr/share/icons/hicolor/48x48/apps/firefox.png"),
					destRelPath: "icons/hicolor/48x48/apps/firefox.png",
				},
				{
					srcPath:     tp("/usr/share/icons/hicolor/symbolic/apps/firefox-symbolic.svg"),
					destRelPath: "icons/hicolor/symbolic/apps/firefox-symbolic.svg",
				},
			},
		},
		{
			name:       "not found icons",
			searchPath: tp("/usr/share"),
			icons:      []string{"non-existence-icon"},
			expected:   []foundItem{},
		},
		{
			name:       "non existent search path is ignored gracefully",
			searchPath: tp("/non/existence/path"),
			icons:      []string{"firefox"},
			expected:   []foundItem{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := findCanonicalIcons(tt.searchPath, tt.icons)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			assert.ElementsMatch(tt.expected, res)
		})
	}
}

func Test_FindAbsPathIcons(t *testing.T) {
	assert := assert.New(t)

	root := setupFileTree(t, "testdata/filesystem/icon-tree.txt")
	var tp = func(path string) string {
		return filepath.Join(root, path)
	}

	tests := []struct {
		name     string
		icons    []string
		expected []foundItem
	}{
		// TODO
		{
			name: "find absolute path icon",
			icons: []string{
				tp("/opt/Messy Editor/resources/icon.png"),
				tp("/opt/Messy Editor/resources/icon2.png"),
				tp("/opt/Messy Editor/resources/icon3.png"),
			},
			expected: []foundItem{
				{
					srcPath: tp("/opt/Messy Editor/resources/icon.png"),
					destRelPath: filepath.Join("pixmaps",
						CanonicalizeIconFileName(filepath.Join(root, "/opt/Messy Editor/resources/icon.png"))),
				},
				{
					srcPath: tp("/opt/Messy Editor/resources/icon2.png"),
					destRelPath: filepath.Join("pixmaps",
						CanonicalizeIconFileName(filepath.Join(root, "/opt/Messy Editor/resources/icon2.png"))),
				},
				{
					srcPath: tp("/opt/Messy Editor/resources/icon3.png"),
					destRelPath: filepath.Join("pixmaps",
						CanonicalizeIconFileName(filepath.Join(root, "/opt/Messy Editor/resources/icon3.png"))),
				},
			},
		},
		{
			name: "not found icons",
			icons: []string{
				tp("/opt/non-existence-path/icon.png"),
			},
			expected: []foundItem{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := findAbsPathIcons(tt.icons)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			assert.ElementsMatch(tt.expected, res)
		})
	}
}
