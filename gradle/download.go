package gradle

import (
	"fmt"
	"path/filepath"

	"github.com/flatmod/flatmod/cache"
	"github.com/flatmod/flatmod/dependency"
	"github.com/flatmod/flatmod/helper"
)

// DownloadLocalDeps downloads local dependencies and returns an error if any dependency
// failed to download. The following dependencies are skipped.
func (w *Workspace) DownloadLocalDeps() error {
	facet := w.Follow.Config.FacetPlatform

	ctx := dependency.DownloadContext{Facet: facet}
	for _, dep := range w.File.Dependencies {
		if !dep.Vendor.ShouldDownload() {
			continue
		}

		_, err := cache.Read(filepath.Join("libraries", dep.Filename(facet)+".jar"),
			helper.ZeroSum(), func() ([]byte, error) {
				fmt.Printf("flatmod: downloading %q (%s)\n", dep.Link, dep.Version.String())
				return dep.Vendor.DownloadJar(dep.Link, dep.Version, ctx)
			},
		)
		if err != nil {
			return fmt.Errorf("downloading %s: %w", dep.Link, err)
		}
	}

	return nil
}
