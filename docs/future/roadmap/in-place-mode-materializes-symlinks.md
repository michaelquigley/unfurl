---
title: in-place mode materializes symlinks
state: evaluating
created: 2026-08-19
tags: [defect]
log:
  - stamp: 2026-08-19
    note: captured from the lore repo; see its docs/journal/2026-08-19.md
  - stamp: 2026-08-19
    note: fix in working tree (EvalSymlinks before the atomic write; regression tests); synthesis in CHANGELOG.md Unreleased
---

Make `unfurl -i <path>` safe when the given path is a symlink: resolve the target (e.g. `filepath.EvalSymlinks`) and rewrite that file, leaving the link itself in place; keep the existing temp-file + rename flow for regular files. Add a regression test that runs the in-place rewrite on a symlink to a fixture and asserts the path is still a symlink and the target's content was updated.

## why

`atomicWriteFile` in `cmd/unfurl/main.go` ends in `os.Rename(tmpName, path)`, which replaces a symlink with a regular file. Found 2026-08-19 in the lore repo, where `AGENTS.md` is a symlink to `CLAUDE.md`: after `unfurl -i AGENTS.md`, git reported a `T` typechange — the link was materialized with the rewritten bytes, while the canonical `CLAUDE.md` kept its old content, silently forking a single source of truth into two files. Recovery there was `ln -sf`; in general the operator's link target is silently left stale.