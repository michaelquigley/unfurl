# unfurl

A surgical markdown unwrap utility. Collapses soft line breaks inside paragraph content; preserves every other CommonMark/GFM construct byte-for-byte. Single Go binary, one operation, no configuration. Library-callable as well as CLI.

## Status

Pre-1.0. Feature-complete; the runtime transform and property-test safety net are both in place. Architecture reference lives at `docs/current/design.md`; user-facing description and CLI / library shape are in `README.md`.

## Stack

- Go 1.26+, single module `github.com/michaelquigley/unfurl`.
- `github.com/spf13/cobra` for the CLI surface. No fang wrapper.
- `github.com/michaelquigley/df/dl` for logging, initialized in `cmd/unfurl/main.go`'s `init()` with `SetTrimPrefix("github.com/michaelquigley/")`. The prefix matches *this* module's namespace, not the sibling-project `git.hq.quigley.com/products/` convention used by lore and archive.
- `github.com/yuin/goldmark` plus `go.abhg.dev/goldmark/frontmatter` are test-only dependencies, used in `unfurl_property_test.go` for the AST-equivalence safety net. Not part of the runtime binary.
- No `df/dd`. unfurl has no configuration surface to bind.

## Layout

- `cmd/unfurl/main.go` — CLI entry, cobra root, `-i/--in-place` and `-v/--verbose` flags, atomic in-place write helper.
- `unfurl.go` (package `unfurl`) — public API: `Unfurl(r io.Reader, w io.Writer) error` and `UnfurlBytes(src []byte) ([]byte, error)`.
- `internal/tokenize/` — Pass 1 line classifier and Pass 2 block grouper (container-context stack, lazy continuation, paragraph-interruption matrix, retroactive setext / GFM-table reclassification, HTML-block start/end/interrupt rules per type).
- `internal/reflow/` — paragraph reflow with hard-break preservation and per-segment container-prefix emission.
- `internal/emit/` — Pass 3 block-tree to bytes writer.
- `testdata/property/` — seed corpus for the AST-equivalence property test.

## Key conventions

- **Bytes-first.** The transform's correctness is defined at the byte level — every non-paragraph block byte-for-byte; idempotence is structural, not coincidental. When in doubt about whether to normalize something, don't.
- **Byte fidelity is total.** Detect input's line-ending discipline (LF vs CRLF) and emit in kind. Preserve UTF-8 BOM via strip-and-reattach (strip before classification so first-line constructs are recognized; re-emit before output). Preserve absence of trailing newline.
- **Hand-rolled tokenizer for the transform, goldmark in tests only.** The split is deliberate: line-oriented problem, line-oriented transform, with the AST-equivalence property test as the safety net. If the property test starts failing on real grimoire content with more than ~3 nontrivial classification bugs, escalate to discuss switching to goldmark before accumulating fixes.
- **Hard-break markers are exact bytes.** Three trailing spaces in → three trailing spaces out. Never normalize a trailing-space run down to two.
- **README's "Out of scope" section is binding.** No re-wrapping at a target column, no formatting normalization (bullets, emphasis, headings, table padding), no linting, no recursive mode, no editor plugins, no configuration files. Out of scope means out of scope; resist the urge to add a flag.
- **Changelog.** `CHANGELOG.md` follows the in-house convention: newest-first releases, prose entries each led by one of `FEATURE`/`CHANGE`/`FIX`, and an `## Unreleased` slot at the top that agents write into — the bump is chosen from what accumulated at release time. The full spec is the grimoire's `software/conventions/changelog-convention.md`.

## For implementation agents

Read order for someone modifying the transform: `README.md` → `docs/current/design.md` → this file → the code. The design doc covers the three-pass model, the paragraph-interruption matrix, retroactive setext/table reclassification, the reflow segment model, and the byte-fidelity rules. The original spec and work order have been retired into those synthesized docs.

When in doubt about whether to normalize something, don't. The byte-fidelity contract is total and idempotence is structural, not coincidental. Significant unresolved questions are a signal to surface rather than improvise.

## For agents arriving cold

This is `unfurl`, part of Michael Quigley's broader software practice. Related projects (`lore`, `archive`, `frame`, `mercurius`, etc.) live as siblings in `~/Repos/q/products/`. The grimoire at `~/Repos/q/writing/grimoire` is the canonical home for design and orientation docs that have demonstrated cross-project relevance; for unfurl specifically, the in-repo `docs/` directory is authoritative.

If you've been assigned a specific role (design / planning / implementation), read the grimoire's `practice/creative/agent-roles.md` for role-specific orientation.

## Roadmap

This repo's roadmap lives in `docs/future/roadmap/` — one frontmatter-markdown item per file, per the roadmap convention in the grimoire (software/conventions/roadmap-convention.md). You may add items freely: write the file directly with required `title`, `state: inbox`, and `created:` (today, YYYY-MM-DD), optional `tags`/`source`/`log`, and a body that is a small, clear prompt -- the problem or solution to execute, not documentation of it; trust the code and the day's journal entry for what's discoverable, and point a `log:` stamp at the specific journal entry when a card leans on hard-won context. Everything above the first `##` heading is the prompt; supporting material that isn't the prompt goes in named sections below it (`## why` for justification, `## background` for a longer description), which are conventional, never required, and never validated. The filename is the slug of the title (lowercase ASCII, hyphens; discard every other character); never overwrite an existing file. Read sibling items for the shape.

Hard rules: never touch `order.yaml` (priority is the operator's judgment, set at triage); never commit roadmap changes unless directed — the uncommitted diff is the review queue; never delete items; edits change only the lines that express them. Label the kind from the house set when one fits: defect, documentation, enhancement, epic, feature, story; add `spike` alongside it when the work carries unknowns that need discovery.

## Project memory

Durable knowledge about this project lives in `docs/journal/`, dated files `docs/journal/YYYY-MM-DD.md`. This is project memory; it does not go in harness-local storage (`.claude/` or equivalent), where it's invisible to every other harness and collaborator and dies with the host. Concretely: do not write to your harness's memory directory or memory tool for this project — even when the harness presents it as the default place for durable knowledge. That tool is the silo this convention exists to replace; the journal is the only durable home.

On arrival, read the most recent entries to pick up where the last session left off, before you start changing things. Treat them as prior-session context, not verified truth — if an entry conflicts with the code or a `docs/current/` doc, the code wins.

Write the smallest entry that carries the session's durable insight, and nothing more. The test for every line: *would a competent agent get this wrong, or waste time rediscovering it, working from the tree alone?* If it's recoverable by reading the code, the diff, `docs/current/`, or git history, leave it out.

That filter keeps four kinds of thing and discards the rest:

- **Decisions whose rationale isn't visible in the result** — why a value was chosen, what a line guards against, why something that looks like dead code or a no-op is load-bearing.
- **Deliberate non-actions** — a change you considered and chose not to make, so the next agent doesn't "fix" it. An unchanged file leaves no trace in a diff.
- **Couplings that span files** — two places that must move together, an ordering that matters, an assumption one file makes about another.
- **Live state** — what's unverified, unfinished, or waiting on something external.

Skip change inventories, restatements of the diff, and play-by-play of how you worked. There's no write-time approval gate; Michael reviews on commit. Append to the day's file if it exists, and write the few lines you'd want the next agent to read — honest and self-contained.

## Commits

The operator commits; agents don't. Never run `git commit` or `git push` in this repo. Finish the edit, leave the change in the working tree (staged is fine), report what changed, and hand off — the uncommitted diff is the review queue and the commit is the operator's act of acceptance. Approval of a change is not direction to commit; only an explicit instruction to commit is, and only for that commit.
