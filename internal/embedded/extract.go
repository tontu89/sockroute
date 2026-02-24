package embedded

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// Extract writes embedded binaries to cacheDir and returns the path to the tun2socks binary.
// It skips writing if a file already exists with the correct content hash.
func Extract(cacheDir string) (tun2socksPath string, err error) {
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return "", fmt.Errorf("create cache dir: %w", err)
	}

	for name, data := range getAssets() {
		destPath := filepath.Join(cacheDir, name)

		if fileMatchesHash(destPath, data) {
			log.Printf("embedded: %s already up to date", name)
			continue
		}

		if err := os.WriteFile(destPath, data, 0755); err != nil {
			return "", fmt.Errorf("extract %s: %w", name, err)
		}
		log.Printf("embedded: extracted %s (%d bytes)", name, len(data))
	}

	return filepath.Join(cacheDir, Tun2SocksBinaryName()), nil
}

// CacheDir returns the default cache directory for extracted binaries.
func CacheDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("get home dir: %w", err)
	}
	return filepath.Join(homeDir, ".sockroute", "bin"), nil
}

func fileMatchesHash(path string, expectedData []byte) bool {
	existing, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	return sha256Hex(existing) == sha256Hex(expectedData)
}

func sha256Hex(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}
