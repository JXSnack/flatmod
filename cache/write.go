package cache

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/JXSnack/flatmod/helper"
)

func Write(path string, checksum [16]byte, data []byte) error {
	// skip if cache isn't initialized
	if InfoDir == "" || FileDir == "" {
		return fmt.Errorf("cache isn't initialized, skipping write for %q", path)
	}

	cachedChecksums[path] = checksum

	if helper.MemCacheEnabled {
		memCache[path] = data
	}

	if !helper.CacheEnabled {
		return nil
	}

	// create directories
	diskPath := filepath.Join(FileDir, path)
	sumPath := filepath.Join(InfoDir, path+".sum")

	if err := os.MkdirAll(filepath.Dir(diskPath), 0700); err != nil {
		return fmt.Errorf("failed cache write: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(sumPath), 0700); err != nil {
		return fmt.Errorf("failed cache write: %w", err)
	}

	// write file
	if err := os.WriteFile(diskPath, data, 0644); err != nil {
		return fmt.Errorf("failed cache write: %w", err)
	}

	// update checksum
	if err := os.WriteFile(sumPath, checksum[:], 0644); err != nil {
		os.Remove(diskPath) // remove cached file
		return fmt.Errorf("failed checksum write: %w", err)
	}

	return nil
}
