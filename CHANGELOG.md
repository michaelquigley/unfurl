# CHANGELOG

## Unreleased

## v0.1.0

FIX: `-i` through a symlink now rewrites the link's target in place and leaves the link itself intact. The previous atomic rename replaced the link's path with a regular file, silently turning link aliases like `AGENTS.md` → `CLAUDE.md` into separate copies.

CHANGE: GitHub Actions CI now runs the race + coverage test suite and golangci-lint on every push and pull request, and pushing a `v*` tag drafts a GitHub release with per-platform binaries via goreleaser.
