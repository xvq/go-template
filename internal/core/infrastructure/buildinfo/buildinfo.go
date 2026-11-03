// Package buildinfo holds build metadata shared by the CLI and HTTP server.
package buildinfo

// Set by scripts/build.go through -ldflags -X. Read-only during execution.
var (
	Version   = "dev"
	Commit    = "unknown"
	BuildTime = "unknown"
)
