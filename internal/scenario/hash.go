package scenario

import (
	"crypto/sha256"
	"encoding/hex"
)

// Hash identifies the exact content of a scenario file. Any change, including
// one to line endings, gives a new hash, so an approval covers only the bytes
// that were reviewed.
func Hash(data []byte) string {
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}
