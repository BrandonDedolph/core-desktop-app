// Package identity tells core-lib which program it is linked into: the
// User-Agent the cover-art lookups send and the repository the "is there a
// newer app?" check reads. internal/app imports it for its init, so its
// tests see it too. The core CLI beside core-app is core-lib's cmd/core,
// given the same identity by scripts/build-all.sh's -X flags.
package identity

import "github.com/BrandonDedolph/core-lib/version"

func init() {
	version.Product = "core-app"
	version.Repo = "BrandonDedolph/core-desktop-app"
}
