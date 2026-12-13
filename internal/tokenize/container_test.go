package tokenize

import (
	"bytes"
	"testing"
)

func TestGroupBlockquoteWithLazyContinuation(t *testing.T) {
	blocks := groupFixture(t, "> alpha\nbeta\n> gamma\n")
	assertBlockKinds(t, blocks, BlockParagraph)
	assertBlockLineCount(t, blocks[0], 3)
	assertLinePrefixRaw(t, blocks[0].Lines[0], "> ", "alpha\n")
	assertLinePrefixRaw(t, blocks[0].Lines[1], "", "beta\n")
	assertLinePrefixRaw(t, blocks[0].Lines[2], "> ", "gamma\n")
}

func TestGroupListItemWithLazyContinuation(t *testing.T) {
	blocks := groupFixture(t, "- alpha\nbeta\n")
	assertBlockKinds(t, blocks, BlockParagraph)
	assertBlockLineCount(t, blocks[0], 2)
	assertLinePrefixRaw(t, blocks[0].Lines[0], "- ", "alpha\n")
	assertLinePrefixRaw(t, blocks[0].Lines[1], "", "beta\n")
}

func TestGroupNestedBlockquote(t *testing.T) {
	blocks := groupFixture(t, "> > alpha\n> > beta\n")
	assertBlockKinds(t, blocks, BlockParagraph)
	assertBlockLineCount(t, blocks[0], 2)
	assertLinePrefixRaw(t, blocks[0].Lines[0], "> > ", "alpha\n")
	assertLinePrefixRaw(t, blocks[0].Lines[1], "> > ", "beta\n")
}

func TestGroupNestedListInsideBlockquote(t *testing.T) {
	blocks := groupFixture(t, "> - alpha\n>   beta\n")
	assertBlockKinds(t, blocks, BlockParagraph)
	assertBlockLineCount(t, blocks[0], 2)
	assertLinePrefixRaw(t, blocks[0].Lines[0], "> - ", "alpha\n")
	assertLinePrefixRaw(t, blocks[0].Lines[1], ">   ", "beta\n")
}

func TestGroupBlockquoteInsideList(t *testing.T) {
	blocks := groupFixture(t, "- > alpha\n  > beta\n")
	assertBlockKinds(t, blocks, BlockParagraph)
	assertBlockLineCount(t, blocks[0], 2)
	assertLinePrefixRaw(t, blocks[0].Lines[0], "- > ", "alpha\n")
	assertLinePrefixRaw(t, blocks[0].Lines[1], "  > ", "beta\n")
}

func TestGroupBlockquoteLazySetextShapeDoesNotReclassify(t *testing.T) {
	blocks := groupFixture(t, "> alpha\n---\n")
	assertBlockKinds(t, blocks, BlockParagraph)
	assertBlockLineCount(t, blocks[0], 2)
	assertLinePrefixRaw(t, blocks[0].Lines[0], "> ", "alpha\n")
	assertLinePrefixRaw(t, blocks[0].Lines[1], "", "---\n")
}

func assertLinePrefixRaw(t *testing.T, line Line, prefix string, raw string) {
	t.Helper()
	if !bytes.Equal(line.Prefix, []byte(prefix)) {
		t.Fatalf("prefix mismatch: want %q got %q", prefix, line.Prefix)
	}
	if !bytes.Equal(line.Raw, []byte(raw)) {
		t.Fatalf("raw mismatch: want %q got %q", raw, line.Raw)
	}
}

func TestGroupListItemTableAfterBlank(t *testing.T) {
	blocks := groupFixture(t, "- intro\n\n  | a | b |\n  |---|---|\n  | 1 | 2 |\n")
	assertBlockKinds(t, blocks, BlockParagraph, BlockBlank, BlockTable)
	assertLinePrefixRaw(t, blocks[0].Lines[0], "- ", "intro\n")
	assertLinePrefixRaw(t, blocks[1].Lines[0], "", "\n")
	assertBlockLineCount(t, blocks[2], 3)
	assertLinePrefixRaw(t, blocks[2].Lines[0], "  ", "| a | b |\n")
	assertLinePrefixRaw(t, blocks[2].Lines[1], "  ", "|---|---|\n")
	assertLinePrefixRaw(t, blocks[2].Lines[2], "  ", "| 1 | 2 |\n")
}

func TestGroupListItemClosedFenceUnderMultiDigitMarker(t *testing.T) {
	blocks := groupFixture(t, "10. intro\n\n    ```\n    code\n    ```\nafter\n")
	assertBlockKinds(t, blocks, BlockParagraph, BlockBlank, BlockFencedCode, BlockParagraph)
	assertLinePrefixRaw(t, blocks[0].Lines[0], "10. ", "intro\n")
	assertBlockLineCount(t, blocks[2], 3)
	assertLinePrefixRaw(t, blocks[2].Lines[0], "    ", "```\n")
	assertLinePrefixRaw(t, blocks[2].Lines[1], "    ", "code\n")
	assertLinePrefixRaw(t, blocks[2].Lines[2], "    ", "```\n")
	assertLinePrefixRaw(t, blocks[3].Lines[0], "", "after\n")
}

func TestGroupListItemOutsideProseAfterBlank(t *testing.T) {
	blocks := groupFixture(t, "- alpha\n\n beta\n gamma\n")
	assertBlockKinds(t, blocks, BlockParagraph, BlockBlank, BlockParagraph)
	assertBlockLineCount(t, blocks[0], 1)
	assertBlockLineCount(t, blocks[2], 2)
	assertLinePrefixRaw(t, blocks[2].Lines[0], "", " beta\n")
}

func TestGroupListItemKeepsSeparatorWhitespace(t *testing.T) {
	blocks := groupFixture(t, "- alpha\n \t\n\n  beta\n")
	assertBlockKinds(t, blocks, BlockParagraph, BlockBlank, BlockParagraph)
	assertBlockLineCount(t, blocks[1], 2)
	assertLinePrefixRaw(t, blocks[1].Lines[0], "", " \t\n")
	assertLinePrefixRaw(t, blocks[1].Lines[1], "", "\n")
	assertLinePrefixRaw(t, blocks[2].Lines[0], "  ", "beta\n")
}

func TestGroupListItemLeavesTrailingBlanksOutside(t *testing.T) {
	doc, err := TokenizeBytes([]byte("- alpha\n\n  beta\n\n\n"))
	if err != nil {
		t.Fatalf("TokenizeBytes returned error: %v", err)
	}
	next, blocks := consumeListItem(doc.Lines, 0)
	if next != 3 {
		t.Fatalf("item end mismatch: want next index 3 (first trailing blank) got %d", next)
	}
	assertBlockKinds(t, blocks, BlockParagraph, BlockBlank, BlockParagraph)
	assertBlockLineCount(t, blocks[1], 1)
	if blocks[1].Lines[0].Index != 1 {
		t.Fatalf("interior blank index mismatch: want 1 got %d", blocks[1].Lines[0].Index)
	}
}

func TestGroupListItemKeepsStraddlingTabOnCodeAfterBlank(t *testing.T) {
	blocks := groupFixture(t, "- Intro\n\n\t  code\n\t  more\n\tprose\n")
	assertBlockKinds(t, blocks, BlockParagraph, BlockBlank, BlockIndentedCode, BlockParagraph)
	assertBlockLineCount(t, blocks[2], 2)
	assertLinePrefixRaw(t, blocks[2].Lines[0], "", "\t  code\n")
	assertLinePrefixRaw(t, blocks[2].Lines[1], "", "\t  more\n")
	assertLinePrefixRaw(t, blocks[3].Lines[0], "\t", "prose\n")
}

func TestGroupListItemTabIndentedFenceAfterBlank(t *testing.T) {
	blocks := groupFixture(t, "- Intro\n\n  \t~~~\n  a\n  b\n  ~~~\n")
	assertBlockKinds(t, blocks, BlockParagraph, BlockBlank, BlockFencedCode)
	assertBlockLineCount(t, blocks[2], 4)
	assertLinePrefixRaw(t, blocks[2].Lines[0], "  \t", "~~~\n")
	assertLinePrefixRaw(t, blocks[2].Lines[1], "  ", "a\n")
	assertLinePrefixRaw(t, blocks[2].Lines[3], "  ", "~~~\n")
}
