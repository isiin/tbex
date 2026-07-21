package appcore_test

import (
	"path/filepath"
	"testing"

	"github.com/isiin/tbex/internal/exporter/appcore"
	"github.com/stretchr/testify/assert"
)

func Test_FindIcons(t *testing.T) {
	root := setupFileTree(t, "testdata/filesystem/icon-tree.txt")
	tp := func(path string) string {
		return filepath.Join(root, path)
	}

	tests := []struct {
		name       string
		searchPath string
		icons      []string
		expected   []appcore.FoundItem
	}{
		{
			name:       "find both canonical and absolute path icons together",
			searchPath: tp("/usr/share"),
			icons: []string{
				"firefox",
				tp("/opt/Messy Editor/resources/icon.png"),
			},
			expected: []appcore.FoundItem{
				// canonical icons
				{
					SrcPath:     tp("/usr/share/icons/hicolor/16x16/apps/firefox.png"),
					DestRelPath: "icons/hicolor/16x16/apps/firefox.png",
				},
				{
					SrcPath:     tp("/usr/share/icons/hicolor/22x22/apps/firefox.png"),
					DestRelPath: "icons/hicolor/22x22/apps/firefox.png",
				},
				{
					SrcPath:     tp("/usr/share/icons/hicolor/24x24/apps/firefox.png"),
					DestRelPath: "icons/hicolor/24x24/apps/firefox.png",
				},
				{
					SrcPath:     tp("/usr/share/icons/hicolor/256x256/apps/firefox.png"),
					DestRelPath: "icons/hicolor/256x256/apps/firefox.png",
				},
				{
					SrcPath:     tp("/usr/share/icons/hicolor/32x32/apps/firefox.png"),
					DestRelPath: "icons/hicolor/32x32/apps/firefox.png",
				},
				{
					SrcPath:     tp("/usr/share/icons/hicolor/48x48/apps/firefox.png"),
					DestRelPath: "icons/hicolor/48x48/apps/firefox.png",
				},
				{
					SrcPath:     tp("/usr/share/icons/hicolor/symbolic/apps/firefox-symbolic.svg"),
					DestRelPath: "icons/hicolor/symbolic/apps/firefox-symbolic.svg",
				},
				// absolute path icon
				{
					SrcPath: tp("/opt/Messy Editor/resources/icon.png"),
					DestRelPath: filepath.Join("pixmaps",
						appcore.CanonicalizeIconFileName(tp("/opt/Messy Editor/resources/icon.png"))),
				},
			},
		},
		{
			name:       "returns empty when icons not found",
			searchPath: tp("/usr/share"),
			icons: []string{
				"non-existence-icon",
				tp("/opt/non-existence-path/icon.png"),
			},
			expected: []appcore.FoundItem{},
		},
		{
			name:       "non existent search path is ignored gracefully",
			searchPath: tp("/non/existence/path"),
			icons:      []string{"firefox"},
			expected:   []appcore.FoundItem{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := appcore.FindIcons(tt.searchPath, tt.icons)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			assert.ElementsMatch(t, tt.expected, res)
		})
	}
}
