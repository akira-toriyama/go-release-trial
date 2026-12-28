# go-release-trial

The repository in which [`actions/go-release`](https://github.com/akira-toriyama/.github/tree/main/actions/go-release)
is tried. Its tool prints its own version and does nothing else.

Every push to `main` runs [`release.yml`](.github/workflows/release.yml): glyph
writes the draft release of the next version, and the action builds the tool,
attests the files and attaches them to the draft. A published release starts
[`update-tap.yml`](.github/workflows/update-tap.yml), which writes the cask to
the trial tap
[`homebrew-go-release-trial`](https://github.com/akira-toriyama/homebrew-go-release-trial).
The releases are trials, and none is meant to be installed.

The tool takes one flag, `--version`. Anything else prints the usage and exits 2.

The draft release follows `main`: each push points it at the pushed commit and
replaces its files.

`v2.0.1` was published on purpose with files built from the commit before its
tag's. `update-tap.yml` refused it, so the tap never held it.
