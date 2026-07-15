package exportapp

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
)

func CanonicalizeIconFileName(fullPath string) string {
	hashSum := sha256.Sum256([]byte(fullPath))
	hash := hex.EncodeToString(hashSum[:])
	return fmt.Sprintf("%s-%s", hash, filepath.Base(fullPath))
}
