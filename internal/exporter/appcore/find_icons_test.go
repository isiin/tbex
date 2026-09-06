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
			name:       "find canonical icons",
			searchPath: tp("/usr/share"),
			icons: []string{
				"firefox",
				"vscode",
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
				// legacy pixmaps icon
				{
					SrcPath:     tp("/usr/share/pixmaps/vscode.png"),
					DestRelPath: "icons/vscode.png",
				},
			},
		},
		{
			name:       "find absolute path icons",
			searchPath: tp("/usr/local/share"),
			icons: []string{
				// tarball firefox
				tp("/opt/firefox/browser/chrome/icons/default/default128.png"),
			},
			expected: []appcore.FoundItem{
				{
					SrcPath: tp("/opt/firefox/browser/chrome/icons/default/default128.png"),
					DestRelPath: filepath.Join("icons",
						appcore.CanonicalizeIconFileName(tp("/opt/firefox/browser/chrome/icons/default/default128.png"))),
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
