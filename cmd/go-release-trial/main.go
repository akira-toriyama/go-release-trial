// Command go-release-trial exists to be released: akira-toriyama/.github's
// actions/go-release builds it into a draft release on every push to main.
package main

import (
	"fmt"
	"os"

	"github.com/akira-toriyama/go-release-trial/internal/version"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		commit := version.Commit
		if len(commit) > 12 {
			commit = commit[:12]
		}
		fmt.Printf("go-release-trial %s (%s, %s)\n", version.Version, commit, version.Date)
		return
	}
	fmt.Fprintln(os.Stderr, "usage: go-release-trial --version    (prints its version, and does nothing else)")
	os.Exit(2)
}

var broken int = "not a number"
