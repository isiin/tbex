package exportapp

import (
	"bytes"
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_transformExec(t *testing.T) {
	assert := assert.New(t)
	tests := []struct {
		value       string
		contID      string
		appName     string
		flags       string
		toolboxPath string
		expected    string
	}{
		{
			value:       "firefox %u",
			contID:      "test",
			appName:     "firefox",
			flags:       "",
			toolboxPath: "/usr/bin/toolbox",
			expected:    "/usr/bin/toolbox run -c test -- firefox %u",
		},
		{
			value:       "firefox --private-window %u",
			contID:      "test",
			appName:     "firefox",
			flags:       "--new-instance",
			toolboxPath: "toolbox",
			expected:    "toolbox run -c test -- firefox --private-window --new-instance %u",
		},
		{
			value:       "firefox --private-window",
			contID:      "test",
			appName:     "firefox",
			flags:       "--new-instance",
			toolboxPath: "/usr/local/bin/toolbox",
			expected:    "/usr/local/bin/toolbox run -c test -- firefox --private-window --new-instance",
		},
		{
			value:       "/usr/share/code/code %F",
			contID:      "test",
			appName:     "code",
			flags:       "--user-data-dir '/var/home/user/work'",
			toolboxPath: "/usr/bin/toolbox",
			expected:    "/usr/bin/toolbox run -c test -- /usr/share/code/code --user-data-dir '/var/home/user/work' %F",
		},
	}
	for i, tt := range tests {
		t.Run(fmt.Sprintf("case%d", i+1), func(t *testing.T) {
			ret := transformExec(tt.value, Param{
				ContID:      tt.contID,
				BinName:     tt.appName,
				ExtraFlags:  tt.flags,
				ToolboxPath: tt.toolboxPath,
			})
			assert.Equal(tt.expected, ret)
		})

	}

}

func Test_transformName(t *testing.T) {
	assert := assert.New(t)
	tests := []struct {
		value    string
		contID   string
		label    string
		expected string
	}{
		{value: "Firefox", contID: "test", label: "", expected: "Firefox (on test)"},
		{value: "Firefox", contID: "test", label: "@my-box", expected: "Firefox@my-box"},
		{value: "Firefox", contID: "test", label: "none", expected: "Firefox"},
	}
	for i, tt := range tests {
		t.Run(fmt.Sprintf("case%d", i+1), func(t *testing.T) {
			ret := transformName(tt.value, Param{
				ContID:      tt.contID,
				ExportLabel: tt.label,
			})
			assert.Equal(tt.expected, ret)
		})

	}

}

func Test_transformIcon(t *testing.T) {
	assert := assert.New(t)
	tests := []struct {
		value    string
		appName  string
		expected string
	}{
		{
			value:    "firefox",
			expected: "firefox"},
		{
			value:    "/opt/my-dirty-app/icons/my-dirty-app.png",
			expected: "74fcfb34e2753fde0b6798f21128c94a4ec4929f376034072c069d9dae431d4e-my-dirty-app"},
		{
			value:    "my-dirty-app.png",
			expected: "my-dirty-app.png",
		},
		{
			value:    "icons/my-dirty-app.png",
			expected: "icons/my-dirty-app.png",
		},
	}
	for i, tt := range tests {
		t.Run(fmt.Sprintf("case%d", i+1), func(t *testing.T) {
			ret := transformIcon(tt.value)
			assert.Equal(tt.expected, ret)
		})
	}

}

func Test_RewriteDesktopFile(t *testing.T) {
	assert := assert.New(t)
	tests := []struct {
		param        Param
		sourcePath   string
		expectedPath string
		expectedErr  bool
	}{
		{
			param: Param{ContID: "test", BinName: "brave-browser", ToolboxPath: "/usr/bin/toolbox",
				ExtraFlags: "--enable-features=AcceleratedVideoEncoder,VaapiIgnoreDriverChecks"},
			sourcePath:   "testdata/desktops/source/brave-browser.desktop",
			expectedPath: "testdata/desktops/expected/brave-browser.desktop",
		},
		{
			param: Param{ContID: "test", BinName: "firefox", ToolboxPath: "/usr/bin/toolbox",
				ExportLabel: "none"},
			sourcePath:   "testdata/desktops/source/firefox.desktop",
			expectedPath: "testdata/desktops/expected/firefox.desktop",
		},
		{
			param: Param{ContID: "test", BinName: "editor", ToolboxPath: "/usr/bin/toolbox",
				ExtraFlags: "--myflg", ExportLabel: "@test"},
			sourcePath:   "testdata/desktops/source/my.dirty.desktop",
			expectedPath: "testdata/desktops/expected/my.dirty.desktop",
		},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("case%d", i+1), func(t *testing.T) {
			in, err1 := os.Open(tt.sourcePath)
			if err1 != nil {
				t.Fatalf("failed to open source path: %v", err1)
			}
			defer in.Close()

			var out bytes.Buffer
			if err := rewriteDesktopFile(tt.param, in, &out); err != nil {
				t.Fatalf("failed to open expected path: %v", err)
			}

			expected, err2 := os.ReadFile(tt.expectedPath)
			if err2 != nil {
				t.Fatalf("failed to open expected path: %v", err2)
			}
			assert.Equal(string(expected), out.String())
		})
	}
}
