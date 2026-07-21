package bincore_test

import (
	"bytes"
	"fmt"
	"os"
	"testing"

	"github.com/isiin/tbex/internal/exporter/bincore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_RewriteDesktopFile(t *testing.T) {
	tests := []struct {
		spec         bincore.ScriptSpec
		expectedPath string
		expectedErr  bool
	}{
		{
			spec: bincore.ScriptSpec{
				ContID: "test01", BinPath: "/usr/bin/nvim", ToolboxPath: "/usr/bin/toolbox",
			},
			expectedPath: "testdata/expected1.sh",
		},
		{
			spec: bincore.ScriptSpec{
				ContID: "test01", BinPath: "/usr/bin/dnf5", ToolboxPath: "toolbox",
				ExtraFlags: "-y upgrade", Sudo: true,
			},
			expectedPath: "testdata/expected2.sh",
		},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("case%d", i+1), func(t *testing.T) {
			var out bytes.Buffer
			if err := bincore.WriteScript(tt.spec, &out); err != nil {
				require.NoError(t, err)
			}

			expected, readErr := os.ReadFile(tt.expectedPath)
			if readErr != nil {
				require.NoError(t, readErr)
			}
			assert.Equal(t, string(expected), out.String())
		})
	}
}
