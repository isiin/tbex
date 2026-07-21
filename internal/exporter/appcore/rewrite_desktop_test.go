package appcore_test

import (
	"bytes"
	"fmt"
	"os"
	"testing"

	"github.com/isiin/tbex/internal/exporter/appcore"
	"github.com/stretchr/testify/assert"
)

func Test_RewriteDesktop(t *testing.T) {
	tests := []struct {
		spec         appcore.RewriteDesktopSpec
		sourcePath   string
		expectedPath string
		expectedErr  bool
	}{
		{
			spec: appcore.RewriteDesktopSpec{ContID: "test", BinName: "brave-browser", ToolboxPath: "/usr/bin/toolbox",
				ExtraFlags: "--enable-features=AcceleratedVideoEncoder,VaapiIgnoreDriverChecks"},
			sourcePath:   "testdata/desktops/source/brave-browser.desktop",
			expectedPath: "testdata/desktops/expected/brave-browser.desktop",
		},
		{
			spec: appcore.RewriteDesktopSpec{ContID: "test", BinName: "firefox", ToolboxPath: "/usr/bin/toolbox",
				ExportLabel: appcore.ExportLabelNone},
			sourcePath:   "testdata/desktops/source/firefox.desktop",
			expectedPath: "testdata/desktops/expected/firefox.desktop",
		},
		{
			spec: appcore.RewriteDesktopSpec{ContID: "test", BinName: "editor", ToolboxPath: "/usr/bin/toolbox",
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
			if err := appcore.RewriteDesktop(tt.spec, in, &out); err != nil {
				t.Fatalf("failed to open expected path: %v", err)
			}

			expected, err2 := os.ReadFile(tt.expectedPath)
			if err2 != nil {
				t.Fatalf("failed to open expected path: %v", err2)
			}
			assert.Equal(t, string(expected), out.String())
		})
	}
}

func Test_transformExec(t *testing.T) {
	tests := []struct {
		value       string
		contID      string
		appName     string
		extraFlags  string
		toolboxPath string
		expected    string
	}{
		{
			value:       "firefox %u",
			contID:      "test",
			appName:     "firefox",
			extraFlags:  "",
			toolboxPath: "/usr/bin/toolbox",
			expected:    "/usr/bin/toolbox run -c test -- firefox %u",
		},
		{
			value:       "firefox --private-window %u",
			contID:      "test",
			appName:     "firefox",
			extraFlags:  "--new-instance",
			toolboxPath: "toolbox",
			expected:    "toolbox run -c test -- firefox --private-window --new-instance %u",
		},
		{
			value:       "firefox --private-window",
			contID:      "test",
			appName:     "firefox",
			extraFlags:  "--new-instance",
			toolboxPath: "/usr/local/bin/toolbox",
			expected:    "/usr/local/bin/toolbox run -c test -- firefox --private-window --new-instance",
		},
		{
			value:       "/usr/share/code/code %F",
			contID:      "test",
			appName:     "code",
			extraFlags:  "--user-data-dir '/var/home/user/work'",
			toolboxPath: "/usr/bin/toolbox",
			expected:    "/usr/bin/toolbox run -c test -- /usr/share/code/code --user-data-dir '/var/home/user/work' %F",
		},
	}
	for i, tt := range tests {
		t.Run(fmt.Sprintf("case%d", i+1), func(t *testing.T) {
			ret := appcore.TransformExec(tt.value, appcore.RewriteDesktopSpec{
				ContID:      tt.contID,
				BinName:     tt.appName,
				ExtraFlags:  tt.extraFlags,
				ToolboxPath: tt.toolboxPath,
			})
			assert.Equal(t, tt.expected, ret)
		})
	}
}

func Test_transformName(t *testing.T) {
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
			ret := appcore.TransformName(tt.value, appcore.RewriteDesktopSpec{
				ContID:      tt.contID,
				ExportLabel: tt.label,
			})
			assert.Equal(t, tt.expected, ret)
		})
	}
}

func Test_transformIcon(t *testing.T) {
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
			ret := appcore.TransformIcon(tt.value)
			assert.Equal(t, tt.expected, ret)
		})
	}
}
