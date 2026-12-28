# go-release-trial

The repository in which [`actions/go-release`](https://github.com/akira-toriyama/.github/tree/main/actions/go-release)
is tried. Its tool prints its own version and does nothing else.

Every push to `main` runs [`release.yml`](.github/workflows/release.yml): glyph
writes the draft release of the next version, and the action builds the tool,
attests the files and attaches them to the draft. Nothing here is published
for a user, and nothing here is installed from.

The tool takes one flag, `--version`.

The draft release follows `main`: each push points it at the pushed commit and
replaces its files.
