package appcore_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/isiin/tbex/internal/exporter/appcore"
	"github.com/stretchr/testify/assert"
)

func Test_InspectDesktop(t *testing.T) {
	tests := []struct {
		binName       string
		path          string
		expected      bool
		expectedIcons []string
		expectedErr   bool
	}{
		{
			path:          "testdata/desktops/source/brave-browser.desktop",
			binName:       "brave-browser",
			expected:      true,
			expectedIcons: []string{"brave-browser"},
		},
		{
			path:          "testdata/desktops/source/com.brave.Browser.desktop",
			binName:       "brave-browser",
			expected:      true,
			expectedIcons: []string{"brave-browser"},
		},
		{
			path:          "testdata/desktops/source/code-url-handler.desktop",
			binName:       "code",
			expected:      true,
			expectedIcons: []string{"vscode"},
		},
		{
			path:          "testdata/desktops/source/code.desktop",
			binName:       "code",
			expected:      true,
			expectedIcons: []string{"vscode"},
		},
		{
			path:     "testdata/desktops/source/my.dirty.desktop",
			binName:  "editor",
			expected: true,
			expectedIcons: []string{
				"/opt/Messy Editor/resources/icon.png",
				"/opt/Messy Editor/resources/icon2.png",
				"/opt/Messy Editor/resources/icon3.png",
			},
		},
		{
			path:          "testdata/desktops/source/my.noicon.desktop",
			binName:       "editor",
			expected:      true,
			expectedIcons: nil,
		},
		{
			path:          "testdata/desktops/source/org.mozilla.firefox.desktop",
			binName:       "firefox",
			expected:      true,
			expectedIcons: []string{"firefox"},
		},
		{
			path:          "testdata/desktops/source/org.mozilla.firefox.desktop",
			binName:       "org.mozilla.firefox",
			expected:      false,
			expectedIcons: nil,
		},
		{
			path:          "testdata/desktops/source/broken.desktop",
			binName:       "org.mozilla.firefox",
			expected:      false,
			expectedIcons: nil,
		},
		{
			path:          "testdata/desktops/source/empty.desktop",
			binName:       "org.mozilla.firefox",
			expected:      false,
			expectedIcons: nil,
		},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("case%d", i+1), func(t *testing.T) {
			assert := assert.New(t)
			file, err := os.Open(tt.path)
			if err != nil {
				t.Fatalf("failed to open file: %v", err)
			}
			defer file.Close()

			matched, icons, err := appcore.InspectDesktop(tt.binName, file)
			assert.Equal(tt.expected, matched)
			assert.ElementsMatch(tt.expectedIcons, icons)
			if tt.expectedErr {
				assert.Error(err)
			} else {
				assert.NoError(err)
			}
		})
	}
}
