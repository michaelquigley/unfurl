# unfurl — design

Reference for `unfurl`'s internals. The user-facing description lives in `README.md`; this document is for someone reading or modifying the transform.

## Overview

`unfurl` is a three-pass line-oriented transform:

1. **Classify** — read the input line-by-line and assign each physical line a `LineKind` from a small fixed alphabet.
2. **Group** — walk the classified lines and emit a flat sequence of typed `Block` records, doing the small amount of contextual reasoning that requires lookback or lookahead.
3. **Emit** — walk the block sequence. Non-paragraph blocks write their original source bytes verbatim. Paragraph blocks pass through `reflow` first, then write.

The transform is hand-rolled rather than driven by a third-party markdown parser. The reasoning: the problem is line-oriented (collapse soft breaks inside paragraphs, preserve everything else), and the byte-for-byte preservation contract for non-paragraph blocks is trivial under a line-classifier model — the original bytes are right there in `Line.Raw`. Goldmark is present only as a test-time safety net (see *The correctness property* below); it is not compiled into the runtime binary.

Top-level pipeline lives in `unfurl.go`:

```go
doc, err := tokenize.Tokenize(r)
blocks := tokenize.Group(doc)
err = emit.Emit(w, doc, blocks)
```

Each pass is a separate package under `internal/`.

## Pass 1 — line classifier

Implemented in `internal/tokenize/tokenize.go`. Operates on the input as a stream of `bufio.Reader.ReadBytes('\n')` slices, so trailing line endings are preserved on `Line.Raw`. A pre-pass strips a leading UTF-8 BOM (`\xEF\xBB\xBF`) if present and records `Document.HadBOM`; all subsequent classification operates on BOM-free input so first-line constructs (frontmatter delimiter, ATX heading) are recognized correctly. A second pre-pass sniffs `Document.LineEnding` — CRLF if the first non-empty line ends `\r\n`, LF otherwise — and tracks `Document.EndedWithNewline` for trailing-newline-presence preservation.

For each line, pattern predicates fire in priority order to assign a `LineKind`:

| Kind | Pattern |
| --- | --- |
| `LineFrontMatterDelimiter` | bare `---` or `+++` |
| `LineATXHeading` | `^#{1,6}( |$)` after up-to-3-space indent |
| `LineHRule` | three or more `-`, `_`, or `*` with optional spaces, after up-to-3-space indent |
| `LineSetextUnderline` | `^=+ *$` or `^-+ *$` (tentative — resolved in pass 2) |
| `LineFence` | three or more `` ` `` or `~`, after up-to-3-space indent |
| `LineHTMLBlockStart` | one of the seven CommonMark HTML block start patterns; `Line.HTMLType` records which |
| `LineBlockquote` | leading `>` after up-to-3-space indent |
| `LineListMarker` | bullet (`-`, `+`, `*`) or ordered (`\d+[.)]`) marker |
| `LineTableDelimiter` | GFM pipe-table delimiter shape (`:?-+:?` cells); `Line.TableDelimiter.CellCount` recorded |
| `LineIndentedCode` | four or more leading spaces or one leading tab |
| `LineReferenceDefinition` | `[label]: dest` on a single line (v1 form only) |
| `LineBlank` | empty or whitespace-only |
| `LineParagraphText` | default fallback |

Several fields ride on the `Line` record for use by pass 2:

- `HardBreak` and `HardBreakMarker` — set when a paragraph-text line ends in two or more trailing spaces or a single trailing backslash. `HardBreakMarker` captures the exact bytes consumed (e.g. `"   "` for a three-space marker) so reflow can re-emit them verbatim. Three trailing spaces in → three trailing spaces out; this is part of the byte-fidelity contract.
- `Indent` — number of leading spaces (with tab expansion), used by the grouper's lazy-continuation logic.
- `Fence`, `HTMLType`, `ListMarker`, `TableDelimiter`, `BlockquotePrefixLen` — populated when the corresponding kind is assigned.
- `ListMarker.ContentOffset` and `ListMarker.ContentColumn` — where the item's content starts, as the byte offset that cuts the opener's text and as the logical column continuation lines must reach. `consumeMarkerPadding` computes both, so the padding rules have one authority, and `consumeListItem` uses `ContentColumn` directly. Normally the offset is the end of the marker's padding run and the column follows from it. When the padding spans five or more columns before nonblank content, CommonMark puts the content one column past the marker, so it opens with indented code: the column is the marker's end column plus one, and the offset consumes one space. A byte offset cannot split a leading tab, so tab-led wide padding cuts at the marker end instead. The derived opener keeps the tab and still classifies as indented code, while the column stays CommonMark's exact value.

The classifier is intentionally context-free. Same-line decisions (is this a fence open? a list marker? a setext underline shape?) are made here. Cross-line decisions (does this setext underline actually close an open paragraph above? does this delimiter row form a valid table with the line above?) are deferred to pass 2.

## Pass 2 — block grouping

Implemented in `internal/tokenize/group.go`. Walks the classified line stream maintaining a stack of **container contexts**: document, blockquote (depth), list-item (content column), fenced-code (closer fence), indented-code, html-block (end rule), frontmatter (closer delimiter). Output is a flat `[]Block` with `BlockKind` matching each construct.

### The paragraph-interruption matrix

A paragraph opens on the first `LineParagraphText` and closes only when one of the following arrives:

| Candidate | Interrupts open paragraph? |
| --- | --- |
| Blank line | yes |
| ATX heading | yes |
| HRule | yes |
| Fence open | yes |
| Frontmatter delimiter | only at line 0 |
| HTML block types 1–6 | yes |
| HTML block type 7 | **no** (demote to paragraph text) |
| Setext underline | yes — only when in the **same container context** as the open paragraph |
| Indented code (4+ spaces) | **no** (continuation of the open paragraph) |
| Ordered list marker | only when start number is `1` **and** item is non-empty |
| Bullet list marker | only when item is non-empty (bare `-` cannot interrupt) |
| Blockquote marker | yes |
| Table delimiter | only when it forms a valid GFM header/delimiter pair (see below) |
| Container close | yes |

Candidates not in the "yes" column are demoted to paragraph text and extend the open paragraph instead. The rows marked "no" are silent-failure hot spots — getting them wrong turns a wrapped paragraph into a misclassified block that then disappears from reflow.

### Lazy continuation

Inside a blockquote, a paragraph-text line *without* a `>` prefix extends the open paragraph at the blockquote level above. Inside a list item, a paragraph-text line whose indent is less than the item's content column but paragraph-shaped extends the open paragraph. Container prefixes are captured **per segment**, not per paragraph (see *Reflow* below) so that hard breaks crossing container shape emit each segment with its source-correct prefix.

Lazy continuation needs an open paragraph, so the list-item grouper tracks one line by line. In an item, indented code continues a paragraph only when one is already open (otherwise it opens a code block), and a setext underline beneath an open paragraph closes it as a heading. Both leave nothing open. While a paragraph is open, any line that `interruptsParagraph` doesn't stop keeps it open. With none open, a quote or list-marker line is judged by its content line once the markers are stripped. `> alpha` and `2. text` open a paragraph that can take a lazy line, but `2. # Heading` does not, and the recursive grouper then makes the actual lazy decision. `closesSetextHeading` and `interruptsParagraph` are shared with `consumeParagraph`, so the item and paragraph groupers agree about when a heading has closed a paragraph. Short of the content column, a list marker starts a new item or list, and a thematic break ends the list. Neither is lazy text, so both return to the enclosing grouper before the lazy check.

### List items across blank lines

A blank line ends a paragraph, not necessarily the list item. When `consumeListItem` reaches a run of blanks, it looks at the next nonblank line. If the item already has content and that line reaches the item's content column, the blanks are kept inside the item with their original `Prefix` and `Raw`. Lazy continuation is cleared, and grouping resumes on the indented-line path. The recursive `groupLines` call then recognizes tables, fences, code, headings and further paragraphs inside the item, with the item's indentation saved as each line's prefix. Otherwise, including trailing blanks at EOF, the item ends at the first blank and the enclosing grouper owns the blanks. A second paragraph in an item therefore reflows with its indentation, and a following sibling marker stays on its own line.

### Retroactive setext reclassification

When a setext underline appears in the **same container context** as the open paragraph immediately above, the paragraph is reclassified as `BlockSetextHeading` (non-reflowable). A `---` or `===` line that arrives via lazy continuation from a different container shape — for example, inside a deeper blockquote level than the paragraph above — does **not** reclassify; it remains continuation text or an HRule per its own context's rules. Under a list item, an unindented `---` is an HRule that ends the list (see *Lazy continuation*). Under a blockquote it is still taken as lazy continuation text (see *Known limitations*). Among the ambiguous setext-vs-HRule-vs-bullet `-` cases, setext wins only when both the same-context rule and the "paragraph open immediately above" rule are satisfied.

### Retroactive table reclassification

A paragraph-text line followed by a candidate table delimiter row becomes a `BlockTable` **only when the two lines form a valid GFM header/delimiter pair**: the delimiter must satisfy GFM's cell shape (`:?-+:?` with optional leading/trailing pipes and surrounding spaces), and its cell count must match the header line's cell count. Cell counting splits each line on unescaped `|`, ignoring a single leading and trailing pipe if present.

If the pair is invalid, both lines remain paragraph and reflow normally. If the pair is valid, body rows accumulate per GFM rules: every following nonblank line is a body row until a blank or a row in the interruption "yes" column. Body rows are accepted regardless of pipe count and regardless of cell-count match with the header — a pipeless single-cell row like `bar` is still a valid body row in GFM. Tables are non-reflowable and emit byte-for-byte including any pipeless rows.

Conservatism here goes one direction only: false-negative on *header* detection is recoverable (the property test catches it as AST divergence on the reflowed paragraph); false-positive turns a real wrapped paragraph that happens to contain a dashes-and-pipes line into a "table" that then passes through silently. Body-row accumulation, by contrast, is permissive — false-negative truncates real tables.

### HTML block start, interrupt, and end rules

Each of the seven CommonMark HTML block types carries its own start pattern, end rule, and paragraph-interrupt rule. Types 1–6 (script/pre/style/textarea, `<!--` comments, `<?` processing instructions, `<!` declarations, `<![CDATA[`, and the block-level tag whitelist) may interrupt an open paragraph; type 7 (any other complete open or close tag on a line by itself) must not. When a candidate type-7 start appears while a paragraph is open, the line is treated as paragraph text and the paragraph continues. The seven type-specific end conditions are encoded inline in the grouper with a unit test per type.

### Reference definitions

V1 supports single-line refdefs only. The multi-line form (title on the following line) is a documented limitation; the property test surfaces it if it bites a real document.

### Known limitations

These are accepted residuals of the hand-rolled grouper. Most are byte-safe missed joins or were already present before the list-item continuation repair. Two are genuine regressions introduced by that repair: *Closed HTML blocks in items* and the lazy-middle-line case under *Opener-prefix setext*. Both can change bytes, but their exposure is narrow enough that they were accepted. Revisit any of them only when a real document hits it:

- **Tab columns.** A derived line's tabs are expanded from the start of the derived text, not from their source column, so tab-indented content inside a container can be misjudged by up to a tab stop. That is not byte-safe in general: a misjudged column can turn code lines inside an item into prose and join them, or the reverse. Two places are handled exactly. List-marker padding has an exact content column (see `ListMarker.ContentColumn`), and `continuationCut` handles item continuation after a retained blank. When a tab straddles the content column, the cut normally consumes the whole tab, which keeps tab-nested outlines (`- a` / `\t- b`) intact. After a retained blank, on a line indented 4+ columns past the content column, the cut stops before the tab instead, so the derived line keeps its code indentation. Also after a retained blank, a fence opener with under 4 columns of item-relative source indentation, but a tab in the whitespace past the cut, is cut at its first nonblank byte. Expanded from column 0, that tab would turn the opener into indented code and let the fence body reflow. Goldmark itself reads such a tab-indented opener as paragraph text, while CommonMark and unfurl read a fence, so the property test can't distinguish the two here. Everywhere else, recursive tab-column tracking is deferred.
- **Literal blocks across containers.** The item grouper does not track an open fence or HTML block when deciding lazy continuation. An outdented line after an unclosed item fence is absorbed into the item and passes through raw, where Goldmark would see outside paragraph text. That is also a missed join.
- **Blockquote lazy `---` and setext state.** `> alpha` followed by `---` reflows to `> alpha ---`, where CommonMark reads a thematic break. The blockquote grouper also lacks the item grouper's open-paragraph tracking, so outside indented code after a quoted setext heading can be joined.
- **Nested quotes and quoted fences in items.** A lazy line after `> > alpha` inside an item is not joined, because the blockquote grouper does not look through a nested quote. A line after a quoted fence's last content line is passed to the quote and absorbed into the fence raw, where CommonMark would start an outside paragraph. Both are missed joins, and both were accepted rather than tracking paragraph state through nested containers.
- **Closed HTML blocks in items.** Lazy continuation is decided line by line, so a closing line such as `-->` can rearm it after an HTML block inside an item. When the item's content column is 5 or more, outside 4-space indented code that immediately follows the block is absorbed and joined. That covers any marker whose content starts at column 5 or later, including three-digit ordered markers, shorter ordered markers with extra padding (`1.   a`) and sufficiently padded bullets (`-    a`). When the content column is under 5, those lines are inside the item, and joining them is correct.
- **Opener-prefix setext.** `sameContainerPrefix` compares prefix bytes, so an underline indented under a list opener (`- Heading` / `  ===`) is not recognized as closing the opener's paragraph and joins it. The same byte comparison misses a setext underline whose heading has an unindented lazy middle line (`- a`, blank, `  Heading`, `continued`, `  ===`), which is then flattened into prose.

## Pass 3 — emit

Implemented in `internal/emit/emit.go`. Walks the flat `[]Block` in order:

- Non-paragraph blocks write `Line.Raw` for each line verbatim. No transformation. This is what makes byte-for-byte preservation trivial — the original bytes are still right there.
- `BlockParagraph` is handed to `reflow.NewParagraph` and then re-emitted as one physical line per segment.
- If `Document.HadBOM`, the BOM is re-prepended as the first bytes of output.
- If `Document.EndedWithNewline` is false and the final emitted byte is `\n`, the trailing newline is suppressed.

The line-ending discipline is preserved by carrying the original line endings on `Line.Raw` for non-paragraph blocks and by using `Document.LineEnding` as the joiner inside reflowed paragraphs.

## Reflow algorithm

Implemented in `internal/reflow/reflow.go`. A paragraph is modeled as an ordered list of **segments** separated by hard breaks; each segment is an ordered list of source lines; each segment carries its own captured prefix (the prefix of *its first source line*):

```go
type Segment struct {
    Prefix          []byte
    Lines           []tokenize.Line
    HardBreakMarker []byte
}

type Paragraph struct {
    Segments []Segment
}
```

Pass 2 builds the segment list while accumulating paragraph lines: each `HardBreak == true` line closes the current segment with its marker recorded and opens a new one whose `Prefix` is captured from the next source line. Reflow then emits one physical line per segment:

```
Prefix + (segment inner content joined with a single space) + (HardBreakMarker if not last) + line-ending
```

N hard breaks → N+1 emitted physical lines, each carrying its own segment prefix. In flat documents this collapses to the simple case (all segments share the same empty or container prefix). In nested containers with hard breaks that cross container shape, each segment emits with its source-correct prefix.

### Byte-fidelity rules in reflow

- **Hard-break markers are exact bytes.** A three-trailing-space marker stays three; a four-trailing-space marker stays four; a backslash hard break stays a backslash. Never normalize a multi-space run down to two.
- **Single trailing non-hard space at a wrap seam is dropped.** When a source line ends with exactly one trailing space immediately before a soft break (`"foo \nbar"`), the trailing space is dropped before joining: `"foo \nbar"` → `"foo bar"`, not `"foo  bar"`. A single trailing space is invisible in compliant renderers, so preserving it would create a visible double-space the author did not write. The property-test comparator encodes the same policy.

## Byte fidelity

The transform's byte-fidelity contract:

1. **Line endings.** Detected once on input and used as the joiner inside reflowed paragraphs and as the suffix on emitted segment lines. LF input → LF output; CRLF input → CRLF output, hard-break joiners included.
2. **UTF-8 BOM.** Stripped before classification (so first-line constructs are recognized correctly) and re-attached as the first bytes of output when `Document.HadBOM` is set.
3. **Trailing newline presence.** If the input did not end with `\n`, the output does not either. Tracked on `Document.EndedWithNewline`.
4. **Non-paragraph blocks.** Every byte from every `Line.Raw` in a non-paragraph block is emitted verbatim, including any trailing whitespace, tabs, mixed indentation in code blocks, and table cell padding.
5. **Hard-break markers.** Re-emitted verbatim from `HardBreakMarker`. No normalization.

Idempotence falls out of these rules structurally rather than coincidentally — there is no formatting step that could decide to "improve" the output of a previous run.

## The correctness property

The load-bearing test, in `unfurl_property_test.go`. For each fixture in `testdata/property/`:

1. Parse the input with goldmark configured for GFM + frontmatter:
   ```go
   goldmark.New(
       goldmark.WithExtensions(
           extension.GFM,
           &frontmatter.Extender{},
       ),
   )
   ```
   Pure CommonMark mode would misread frontmatter as a setext heading and fail comparisons for reasons unrelated to anything the transform is doing.
2. Run `Unfurl` on the input.
3. Parse the output with the same goldmark configuration.
4. Walk both ASTs with a custom comparator and assert equivalence.

The comparator compares `node.Kind()` and kind-specific structural attributes (heading level, list ordering, fence info string, blockquote nesting, table alignment). For text leaves, source bytes are compared **exactly**, with one and only one normalization: an `ast.SoftLineBreak` token is treated as a single ASCII space. No collapsing of multi-space runs, no tab normalization, no other whitespace fuzzing. The transform is authorized to replace soft breaks with a space and nothing else; the comparator matches that authorization precisely so anything broader is caught.

For byte-significant nodes (`ast.FencedCodeBlock`, `ast.CodeBlock`, `ast.HTMLBlock`, raw HTML inline, code spans, and frontmatter nodes from the `frontmatter` extension), bytes are compared exactly. No normalization.

Two operational properties fall out of the AST invariant:

- **Idempotence.** `UnfurlBytes(UnfurlBytes(src)) == UnfurlBytes(src)` byte-for-byte, asserted for every fixture.
- **Construct preservation.** The byte-for-byte preservation of code, tables, HTML, frontmatter, and reference definitions means running `unfurl` on a grimoire note or project README will not subtly alter a code block's indentation, a mermaid diagram's structure, or a YAML block's formatting.

## Test layers

- **`internal/tokenize/tokenize_test.go`** — one row per `LineKind`, every variant covered.
- **`internal/tokenize/group_test.go`, `container_test.go`, `table_test.go`** — block-grouping cases including lazy continuation, retroactive setext and table reclassification, the paragraph-interruption matrix, HTML block end conditions per type, frontmatter at line 0, container nesting.
- **`internal/reflow/reflow_test.go`** — single-line, multi-line, internal hard break with each marker variant, multi-segment per-prefix capture, hard-break marker byte-fidelity (three-, four-space, backslash).
- **`internal/emit/emit_test.go`** — emit pass against assembled block sequences.
- **`unfurl_test.go`** — public-API smoke tests, construct-preservation table (fenced code, indented code, GFM table, all seven HTML block types, YAML and TOML frontmatter, refdef collections), scenario tests, edge cases (empty, CRLF, BOM combinations, trailing-newline-absent, mixed tabs/spaces, unclosed fence).
- **`unfurl_property_test.go`** — AST-equivalence property test and idempotence test over `testdata/property/`. Seed corpus: every scenario from `README.md`, several grimoire-style notes, and explicit fixtures for the silent-failure cases (paragraph-interruption matrix "no" rows, the comparator-tightness fixtures, GFM table edge cases, blocks after a blank inside a list item).
- **`cmd/unfurl/main_test.go`** — CLI integration: stdin path, file-arg path, in-place path (file rewritten, mode preserved), in-place through a symlink (link preserved, target rewritten, mode preserved; symlink chains resolve fully; broken link fails at `stat`), `-i` without file arg (error), missing file (wrapped error).

Run via `make test` — `go test ./... -count=1 && go vet ./...`.
