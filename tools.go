//go:build tools

// This file is never built. It keeps core-lib's cli package (and cobra with
// it) in go.mod, because scripts/build-all.sh builds the core CLI that ships
// beside core-app straight from github.com/BrandonDedolph/core-lib/cmd/core.
package tools

import _ "github.com/BrandonDedolph/core-lib/cli"
