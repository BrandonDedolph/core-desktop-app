// Package identity tells core-lib which program it is linked into: the
// User-Agent the cover-art lookups send and the repository the "is there a
// newer app?" check reads. Both executables (core and core-app) ship
// together from this repository, so they share one identity. internal/app
// and internal/cli import it for its init, so their tests see it too.
package identity

import "github.com/BrandonDedolph/core-lib/version"

func init() {
	version.Product = "core-app"
	version.Repo = "BrandonDedolph/core-desktop-app"
}
