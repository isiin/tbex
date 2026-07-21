package appcore_test

import (
	"fmt"
	"testing"

	"github.com/isiin/tbex/internal/exporter/appcore"
	"github.com/stretchr/testify/assert"
)

func Test_canonicalizeIconFileName(t *testing.T) {
	assert := assert.New(t)
	tests := []struct {
		fullPath string
		expected string
	}{
		{
			fullPath: "/opt/firefox/browser/chrome/icons/default/default128.png",
			expected: "5ad1a739f003498ff39292740e25b7bec3c1e0e8e1ce229ab318a188557cd9b5-default128.png",
		},
		{
			fullPath: "/opt/firefox/browser/chrome/icons/default/default129.png",
			expected: "49d65f8d2fc8df94e0253a26ebcd32d35d8210307f5633a1ac3b96511280d478-default129.png",
		},
	}
	for i, tt := range tests {
		t.Run(fmt.Sprintf("case%d", i+1), func(_ *testing.T) {
			actual := appcore.CanonicalizeIconFileName(tt.fullPath)
			assert.Equal(tt.expected, actual)
		})
	}
}
