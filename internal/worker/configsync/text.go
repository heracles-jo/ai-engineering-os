package configsync

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

func splitNul(b []byte) [][]byte {
	return bytes.Split(bytes.TrimSuffix(b, []byte{0}), []byte{0})
}

func cutTab(item []byte) (meta, path string, found bool) {
	return strings.Cut(string(item), "\t")
}

func fieldsOf(meta string) []string { return strings.Fields(meta) }

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
