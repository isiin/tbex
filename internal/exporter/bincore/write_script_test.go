package bincore

import (
	"bytes"
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_RewriteDesktopFile(t *testing.T) {
	assert := assert.New(t)
	require := require.New(t)
	tests := []struct {
		expectedPath string
		spec         ExportSpec
		expectedErr  bool
	}{
		{
			spec:         ExportSpec{ContID: "test01", BinPath: "/usr/bin/nvim", ToolboxPath: "/usr/bin/toolbox"},
			expectedPath: "testdata/expected1.sh",
		},
		{
			spec: ExportSpec{ContID: "test01", BinPath: "/usr/bin/dnf5", ToolboxPath: "toolbox",
				ExtraFlags: "-y upgrade", Sudo: true},
			expectedPath: "testdata/expected2.sh",
		},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("case%d", i+1), func(_ *testing.T) {
			var out bytes.Buffer
			if err := WriteScript(tt.spec, &out); err != nil {
				require.NoError(err)
			}

			expected, err2 := os.ReadFile(tt.expectedPath)
			if err2 != nil {
				require.NoError(err2)
			}
			assert.Equal(string(expected), out.String())
		})
	}
}
