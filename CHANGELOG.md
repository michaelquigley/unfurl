# CHANGELOG

## Unreleased

## v0.1.1

FIX: A blank line inside a list item no longer ends the item. Tables, fenced and indented code, and further paragraphs indented under an item now keep their structure. Previously a table under a numbered step was collapsed onto one line, and a second paragraph swallowed the items that followed it. A list marker or `---` placed short of an item's content column now starts a new list or ends the list rather than being joined into the item's text. A marker followed by five or more columns of padding now opens indented code, as CommonMark specifies. Tab-led padding included.

## v0.1.0

FIX: `-i` through a symlink now rewrites the link's target in place and leaves the link itself intact. The previous atomic rename replaced the link's path with a regular file, silently turning link aliases like `AGENTS.md` → `CLAUDE.md` into separate copies.

CHANGE: GitHub Actions CI now runs the race + coverage test suite and golangci-lint on every push and pull request, and pushing a `v*` tag drafts a GitHub release with per-platform binaries via goreleaser.
