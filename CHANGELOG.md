# CHANGELOG

## Unreleased

FIX: `-i` through a symlink now rewrites the link's target in place and leaves the link itself intact. The previous atomic rename replaced the link's path with a regular file, silently turning link aliases like `AGENTS.md` → `CLAUDE.md` into separate copies.
