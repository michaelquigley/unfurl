# Blocks after a blank line in a list item — work order

## Stage 1 — retain the item across an interior blank

1. Put the two original [roadmap inputs](roadmap/indented-blocks-inside-list-items-are-unwrapped.md) in separate Markdown files under `testdata/property/`. In `unfurl_test.go`, compare each fixture with its `UnfurlBytes` output byte-for-byte. For the [wrapped example](list-item-continuation-blocks.md), assert that only the break before “uses a prefix” becomes a space. Confirm all three fail before the repair.
2. In `internal/tokenize/group.go`, have `consumeListItem` look past a run of blanks. If the item already has content and the next nonblank line reaches `contentColumn`, retain the blanks with their original `Prefix` and `Raw`, clear lazy continuation and resume the existing indented-line path. Otherwise, including at EOF, return at the first blank for the enclosing grouper to handle.
3. Before accepting a lazy continuation, return a recognized list marker short of the item's content column to the enclosing grouper. Under `2. Item`, follow a second paragraph immediately with `3)` and some text. With two leading spaces the marker starts a separate list. With three it reaches the content column and the line joins the paragraph under the existing `interruptsParagraph` rule.
4. In `internal/tokenize/container_test.go`, check block kinds and prefixes for a table under a bullet, a closed fence under a multi-digit marker, and outside prose after a blank. Check separator whitespace and trailing blanks. At the public API, cover CRLF without a final newline and a wrapped second paragraph with a lazy continuation and a three-space hard break.
5. Return a thematic break short of the item's content column to the enclosing grouper before the lazy continuation check. Test a wrapped second paragraph followed immediately by an unindented `---` and two lines of outside prose. Each paragraph should unwrap separately and the break should keep its own line byte-for-byte.
6. Run `make test`. Record the fix under `## Unreleased` in `CHANGELOG.md` and the blank-line rule in `docs/current/design.md` when the repair lands.

## Regression check

Compare the candidate with the pre-fix binary on mixed tabs and spaces, wide marker padding, and unclosed fences or HTML comments followed by outside prose. Include `"100. Item\n\n     Heading\n     =======\n    outside code\n    more code\n"`. The two code lines after the heading must stay separate. Check for newly joined code or heading lines, lost quote prefixes and missed prose joins. If a case regresses, capture the input and address that failure. Bring any broader parser change back for a scope decision.
