package exportbin

import (
	"bytes"
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_RewriteDesktopFile(t *testing.T) {
	assert := assert.New(t)
	tests := []struct {
		param        Param
		expectedPath string
		expectedErr  bool
	}{
		{
			param:        Param{ContID: "test01", BinPath: "/usr/bin/nvim", ToolboxPath: "/usr/bin/toolbox"},
			expectedPath: "testdata/expected1.sh",
		},
		{
			param: Param{ContID: "test01", BinPath: "/usr/bin/dnf5", ToolboxPath: "toolbox",
				ExtraFlags: "-y upgrade", Sudo: true},
			expectedPath: "testdata/expected2.sh",
		},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("case%d", i+1), func(t *testing.T) {

			var out bytes.Buffer
			if err := writeScript(tt.param, &out); err != nil {
				assert.NoError(err)
			}

			expected, err2 := os.ReadFile(tt.expectedPath)
			if err2 != nil {
				assert.NoError(err2)
			}
			assert.Equal(string(expected), out.String())
		})
	}
}
