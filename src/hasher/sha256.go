package hasher

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
)

const bufferSize = 64 * 1024 // 64 KB streaming buffer

// FileSHA256 computes the hex-encoded SHA-256 digest of a file using a fixed buffer.
func FileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("failed to open %q: %w", path, err)
	}
	defer f.Close()

	h := sha256.New()
	buf := make([]byte, bufferSize)

	if _, err := io.CopyBuffer(h, f, buf); err != nil {
		return "", fmt.Errorf("failed to hash %q: %w", path, err)
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}
