package appcore_test

import (
	"path/filepath"
	"testing"

	"github.com/isiin/tbex/internal/exporter/appcore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_FindDesktops(t *testing.T) {
	var tp = func(path string) string {
		return filepath.Join("testdata/filesystem/desktop-tree", path)
	}

	tests := []struct {
		name             string
		binName          string
		shareDirs        []string
		excludes         []string
		expectedFounds   []appcore.FoundItem
		expectedIcons    []string
		expectedShareDir string
	}{
		{
			name:      "find code desktop",
			binName:   "code",
			shareDirs: []string{tp("/usr/local/share"), tp("/usr/share")},
			expectedFounds: []appcore.FoundItem{
				{
					SrcPath:     tp("/usr/share/applications/code.desktop"),
					DestRelPath: "applications/code.desktop",
				},
				{
					SrcPath:     tp("/usr/share/applications/code-url-handler.desktop"),
					DestRelPath: "applications/code-url-handler.desktop",
				},
			},
			expectedIcons:    []string{"vscode"},
			expectedShareDir: tp("/usr/share"),
		},
		{
			name:      "find brave-browser with --exclude flag",
			binName:   "brave-browser",
			shareDirs: []string{tp("/usr/local/share"), tp("/usr/share")},
			excludes:  []string{"com.brave", "brave-browser2"},
			expectedFounds: []appcore.FoundItem{
				{
					SrcPath:     tp("/usr/share/applications/brave-browser.desktop"),
					DestRelPath: "applications/brave-browser.desktop",
				},
			},
			expectedIcons:    []string{"brave-browser"},
			expectedShareDir: tp("/usr/share"),
		},
		{
			name:      "find tarball firefox desktop",
			binName:   "firefox",
			shareDirs: []string{tp("/usr/local/share"), tp("/usr/share")},
			expectedFounds: []appcore.FoundItem{
				{
					SrcPath:     tp("/usr/local/share/applications/firefox.desktop"),
					DestRelPath: "applications/firefox.desktop",
				},
			},
			expectedIcons: []string{
				"/opt/firefox/browser/chrome/icons/default/default128.png",
			},
			expectedShareDir: tp("/usr/local/share"),
		},
		{
			name:             "not found desktop",
			binName:          "non-existent-app",
			shareDirs:        []string{tp("/usr/local/share"), tp("/usr/share")},
			expectedFounds:   []appcore.FoundItem{},
			expectedIcons:    []string{},
			expectedShareDir: "",
		},
		{
			name:      "non existent search dir is ignored gracefully",
			binName:   "firefox",
			shareDirs: []string{tp("/non-existent-share"), tp("/usr/share")},
			expectedFounds: []appcore.FoundItem{
				{
					SrcPath:     tp("/usr/share/applications/org.mozilla.firefox.desktop"),
					DestRelPath: "applications/org.mozilla.firefox.desktop",
				},
			},
			expectedIcons:    []string{"firefox"},
			expectedShareDir: tp("/usr/share"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert := assert.New(t)
			require := require.New(t)
			found, icons, shareDir, err := appcore.FindDesktops(tt.binName, tt.shareDirs, tt.excludes)
			require.NoError(err)
			assert.Equal(tt.expectedShareDir, shareDir)
			assert.ElementsMatch(tt.expectedIcons, icons)
			assert.ElementsMatch(tt.expectedFounds, found)
		})
	}
}
