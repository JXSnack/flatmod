package cache

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/JXSnack/flatmod/helper"
)

// memCache maps cache paths to their content to avoid unnecessary reading
var memCache = make(map[string][]byte)

// IsCached checks whether something is cached in memory or on the filesystem.
// It does not check checksums.
func IsCached(path string) bool {
	if helper.MemCacheEnabled {
		_, isInMemCache := memCache[path]
		if isInMemCache {
			return true
		}
	}

	if helper.CacheEnabled {
		diskPath := filepath.Join(FileDir, path)
		_, err := os.Stat(diskPath)
		return err == nil
	}

	helper.Vprintln("NOT CACHED")
	return false
}

func readMemOrFs(path string) ([]byte, error) {
	if helper.MemCacheEnabled {
		data, ok := memCache[path]
		if ok {
			return data, nil
		}
	}

	if helper.CacheEnabled {
		diskPath := filepath.Join(FileDir, path)
		data, err := os.ReadFile(diskPath)
		return data, err
	}

	return nil, fmt.Errorf("path could not be found in memory or filesystem cache")
}
