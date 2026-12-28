// Package version holds what the release build stamps into the binary.
package version

// The linker sets these three in a release build (-X). A build without the
// flags keeps the values below.
var (
	Version = "dev"
	Commit  = ""
	Date    = ""
)
