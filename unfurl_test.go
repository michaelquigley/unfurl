package unfurl

import (
	"bytes"
	"strings"
	"testing"
)

func TestUnfurlCopiesInputToOutput(t *testing.T) {
	src := "one\nwrapped paragraph\n\n```go\nfmt.Println(\"preserved\")\n```\n"
	want := "one wrapped paragraph\n\n```go\nfmt.Println(\"preserved\")\n```\n"
	var out bytes.Buffer

	if err := Unfurl(strings.NewReader(src), &out); err != nil {
		t.Fatalf("Unfurl returned error: %v", err)
	}
	if got := out.String(); got != want {
		t.Fatalf("output mismatch:\nwant %q\n got %q", want, got)
	}
}

func TestUnfurlBytesReturnsFreshCopy(t *testing.T) {
	src := []byte("alpha beta\n")

	got, err := UnfurlBytes(src)
	if err != nil {
		t.Fatalf("UnfurlBytes returned error: %v", err)
	}
	if !bytes.Equal(got, src) {
		t.Fatalf("output mismatch:\nwant %q\n got %q", src, got)
	}

	got[0] = 'A'
	if src[0] != 'a' {
		t.Fatal("UnfurlBytes returned a slice aliasing the input")
	}
}

func TestScenarioAlreadyUnwrapped(t *testing.T) {
	src := []byte("# Title\n\nA paragraph on one physical line.\n\n```mermaid\ngraph TD\n  A --> B\n```\n")
	got, err := UnfurlBytes(src)
	if err != nil {
		t.Fatalf("UnfurlBytes returned error: %v", err)
	}
	if !bytes.Equal(got, src) {
		t.Fatalf("already-unwrapped document changed:\nwant %q\n got %q", src, got)
	}
}

func TestScenarioHardBreakPreserved(t *testing.T) {
	src := []byte("This sentence keeps its pause.   \nThe surrounding paragraph\nstill reflows.\n")
	want := []byte("This sentence keeps its pause.   \nThe surrounding paragraph still reflows.\n")
	got, err := UnfurlBytes(src)
	if err != nil {
		t.Fatalf("UnfurlBytes returned error: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("hard-break output mismatch:\nwant %q\n got %q", want, got)
	}
}

func TestBackslashHardBreakPreserved(t *testing.T) {
	src := []byte("This sentence keeps its pause.\\\nThe surrounding paragraph\nstill reflows.\n")
	want := []byte("This sentence keeps its pause.\\\nThe surrounding paragraph still reflows.\n")
	got, err := UnfurlBytes(src)
	if err != nil {
		t.Fatalf("UnfurlBytes returned error: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("hard-break output mismatch:\nwant %q\n got %q", want, got)
	}
}

func TestScenarioTable(t *testing.T) {
	src := []byte("| name | value |\n| --- | ---: |\n| alpha | 1 |\n| beta | 2 |\n")
	got, err := UnfurlBytes(src)
	if err != nil {
		t.Fatalf("UnfurlBytes returned error: %v", err)
	}
	if !bytes.Equal(got, src) {
		t.Fatalf("table changed:\nwant %q\n got %q", src, got)
	}
}

func TestScenarioWrappedListItem(t *testing.T) {
	src := []byte("- this is a list item whose body\n  has been wrapped across multiple\n  physical lines\n- second item\n")
	want := []byte("- this is a list item whose body has been wrapped across multiple physical lines\n- second item\n")
	got, err := UnfurlBytes(src)
	if err != nil {
		t.Fatalf("UnfurlBytes returned error: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("list output mismatch:\nwant %q\n got %q", want, got)
	}
}

func TestScenarioBlockquote(t *testing.T) {
	src := []byte("> a quoted paragraph that has been\n> wrapped at the source. each line\n> begins with the marker.\n")
	want := []byte("> a quoted paragraph that has been wrapped at the source. each line begins with the marker.\n")
	got, err := UnfurlBytes(src)
	if err != nil {
		t.Fatalf("UnfurlBytes returned error: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("blockquote output mismatch:\nwant %q\n got %q", want, got)
	}
}

func TestBlockquoteLazyContinuation(t *testing.T) {
	src := []byte("> alpha\nbeta\n> gamma\n")
	want := []byte("> alpha beta gamma\n")
	got, err := UnfurlBytes(src)
	if err != nil {
		t.Fatalf("UnfurlBytes returned error: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("blockquote output mismatch:\nwant %q\n got %q", want, got)
	}
}

func TestListItemHardBreakUsesContinuationPrefix(t *testing.T) {
	src := []byte("- alpha   \n  beta\ngamma\n")
	want := []byte("- alpha   \n  beta gamma\n")
	got, err := UnfurlBytes(src)
	if err != nil {
		t.Fatalf("UnfurlBytes returned error: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("list output mismatch:\nwant %q\n got %q", want, got)
	}
}

func TestNestedContainers(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "nested blockquote",
			src:  "> > alpha\n> > beta\n",
			want: "> > alpha beta\n",
		},
		{
			name: "list inside blockquote",
			src:  "> - alpha\n>   beta\n",
			want: "> - alpha beta\n",
		},
		{
			name: "blockquote inside list",
			src:  "- > alpha\n  > beta\n",
			want: "- > alpha beta\n",
		},
		{
			name: "nested list",
			src:  "- parent\n  - child\n    continuation\n",
			want: "- parent\n  - child continuation\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := UnfurlBytes([]byte(tt.src))
			if err != nil {
				t.Fatalf("UnfurlBytes returned error: %v", err)
			}
			if string(got) != tt.want {
				t.Fatalf("nested output mismatch:\nwant %q\n got %q", tt.want, string(got))
			}
		})
	}
}

func TestBlockquoteLazySetextShapeReflowsAsParagraph(t *testing.T) {
	src := []byte("> alpha\n---\n")
	want := []byte("> alpha ---\n")
	got, err := UnfurlBytes(src)
	if err != nil {
		t.Fatalf("UnfurlBytes returned error: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("blockquote output mismatch:\nwant %q\n got %q", want, got)
	}
}

func TestTableWithPipelessBodyRowPreserved(t *testing.T) {
	src := []byte("| a | b |\n| --- | --- |\n| x | y |\nbar\n")
	got, err := UnfurlBytes(src)
	if err != nil {
		t.Fatalf("UnfurlBytes returned error: %v", err)
	}
	if !bytes.Equal(got, src) {
		t.Fatalf("table changed:\nwant %q\n got %q", src, got)
	}
}

func TestInvalidTableCandidateReflowsAsParagraph(t *testing.T) {
	src := []byte("a | b\n| --- | --- | --- |\ncontinues\n")
	want := []byte("a | b | --- | --- | --- | continues\n")
	got, err := UnfurlBytes(src)
	if err != nil {
		t.Fatalf("UnfurlBytes returned error: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("invalid table output mismatch:\nwant %q\n got %q", want, got)
	}
}

func TestConstructPreservation(t *testing.T) {
	tests := []struct {
		name string
		src  string
	}{
		{name: "atx heading", src: "# Heading\n"},
		{name: "setext heading", src: "Heading\n---\n"},
		{name: "hrule", src: "***\n"},
		{name: "fenced go code", src: "```go\nfmt.Println(\"x\")\n```\n"},
		{name: "fenced mermaid", src: "```mermaid\ngraph TD\n  A --> B\n```\n"},
		{name: "indented code", src: "    code\n    more\n"},
		{name: "gfm table", src: "| a | b |\n| --- | --- |\n| x | y |\n"},
		{name: "html type 1", src: "<script>\nconst x = 1;\n</script>\n"},
		{name: "html type 2", src: "<!--\ncomment\n-->\n"},
		{name: "html type 3", src: "<?pi\n?>\n"},
		{name: "html type 4", src: "<!DOCTYPE html>\n"},
		{name: "html type 5", src: "<![CDATA[\ntext\n]]>\n"},
		{name: "html type 6", src: "<div>\ntext\n\n"},
		{name: "html type 7", src: "<custom-tag>\ntext\n\n"},
		{name: "yaml frontmatter", src: "---\ntitle: x\n---\n"},
		{name: "toml frontmatter", src: "+++\ntitle = \"x\"\n+++\n"},
		{name: "reference definitions", src: "[a]: https://example.com/a\n[b]: https://example.com/b\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := UnfurlBytes([]byte(tt.src))
			if err != nil {
				t.Fatalf("UnfurlBytes returned error: %v", err)
			}
			if string(got) != tt.src {
				t.Fatalf("construct changed:\nwant %q\n got %q", tt.src, string(got))
			}
		})
	}
}

func TestByteFidelityEdgeCases(t *testing.T) {
	tests := []struct {
		name string
		src  []byte
		want []byte
	}{
		{name: "empty input", src: []byte{}, want: []byte{}},
		{name: "single newline", src: []byte("\n"), want: []byte("\n")},
		{name: "no trailing newline", src: []byte("alpha\nbeta"), want: []byte("alpha beta")},
		{name: "crlf paragraph", src: []byte("alpha\r\nbeta\r\n"), want: []byte("alpha beta\r\n")},
		{name: "mixed endings use first non-empty discipline", src: []byte("alpha\r\nbeta\n"), want: []byte("alpha beta\r\n")},
		{name: "crlf hard break", src: []byte("alpha  \r\nbeta\r\n"), want: []byte("alpha  \r\nbeta\r\n")},
		{name: "bom plain paragraph", src: append([]byte{0xEF, 0xBB, 0xBF}, []byte("alpha\nbeta\n")...), want: append([]byte{0xEF, 0xBB, 0xBF}, []byte("alpha beta\n")...)},
		{name: "bom yaml frontmatter", src: append([]byte{0xEF, 0xBB, 0xBF}, []byte("---\ntitle: x\n---\nbody\n")...), want: append([]byte{0xEF, 0xBB, 0xBF}, []byte("---\ntitle: x\n---\nbody\n")...)},
		{name: "bom atx heading", src: append([]byte{0xEF, 0xBB, 0xBF}, []byte("# title\n")...), want: append([]byte{0xEF, 0xBB, 0xBF}, []byte("# title\n")...)},
		{name: "unclosed fence", src: []byte("```go\nfmt.Println(\"x\")"), want: []byte("```go\nfmt.Println(\"x\")")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := UnfurlBytes(tt.src)
			if err != nil {
				t.Fatalf("UnfurlBytes returned error: %v", err)
			}
			if !bytes.Equal(got, tt.want) {
				t.Fatalf("output mismatch:\nwant %q\n got %q", tt.want, got)
			}
		})
	}
}

func TestListItemContinuationFixturesUnchanged(t *testing.T) {
	for _, path := range []string{
		"testdata/property/list-item-table.md",
		"testdata/property/list-item-continuation-paragraph.md",
	} {
		t.Run(path, func(t *testing.T) {
			src := readFixture(t, path)
			got, err := UnfurlBytes(src)
			if err != nil {
				t.Fatalf("UnfurlBytes returned error: %v", err)
			}
			if !bytes.Equal(got, src) {
				t.Fatalf("list-item continuation changed:\nwant %q\n got %q", src, got)
			}
		})
	}
}

func TestListItemContinuationBlocks(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "wrapped second paragraph joins only its soft break",
			src:  "2. Choose the provider.\n\n   In hosted mode every request\n   uses a prefix.\n3. Send the request.\n",
			want: "2. Choose the provider.\n\n   In hosted mode every request uses a prefix.\n3. Send the request.\n",
		},
		{
			name: "crlf without final newline",
			src:  "1. intro\r\n\r\n   wrapped second\r\n   paragraph\r\n2. next",
			want: "1. intro\r\n\r\n   wrapped second paragraph\r\n2. next",
		},
		{
			name: "second paragraph with lazy continuation and three-space hard break",
			src:  "1. intro\n\n   alpha\nbeta   \n   gamma\n   delta\n2. next\n",
			want: "1. intro\n\n   alpha beta   \n   gamma delta\n2. next\n",
		},
		{
			name: "marker short of content column starts a separate list",
			src:  "2. Item\n\n   second\n   paragraph\n  3) text\n",
			want: "2. Item\n\n   second paragraph\n  3) text\n",
		},
		{
			name: "marker at content column joins the paragraph",
			src:  "2. Item\n\n   second\n   paragraph\n   3) text\n",
			want: "2. Item\n\n   second paragraph 3) text\n",
		},
		{
			name: "unindented thematic break ends the item",
			src:  "1. intro\n\n   second\n   paragraph\n---\noutside\nprose\n",
			want: "1. intro\n\n   second paragraph\n---\noutside prose\n",
		},
		{
			name: "unindented thematic break after the opener ends the item",
			src:  "- alpha\n---\n",
			want: "- alpha\n---\n",
		},
		{
			name: "outside code after item setext heading stays separate",
			src:  "100. Item\n\n     Heading\n     =======\n    outside code\n    more code\n",
			want: "100. Item\n\n     Heading\n     =======\n    outside code\n    more code\n",
		},
		{
			name: "outside code after item code block stays separate",
			src:  "100. Item\n\n         code\n    outside code\n    more code\n",
			want: "100. Item\n\n         code\n    outside code\n    more code\n",
		},
		{
			name: "outside prose after item code block still joins",
			src:  "- Item\n\n      code\noutside\nprose\n",
			want: "- Item\n\n      code\noutside prose\n",
		},
		{
			name: "wide marker padding keeps item code lines separate",
			src:  "1.     wide padding\n\n       second\n       paragraph\n2.     next\n",
			want: "1.     wide padding\n\n       second\n       paragraph\n2.     next\n",
		},
		{
			name: "outside prose after wide-padded item code does not join it",
			src:  "1.     wide padding\nlazy\n",
			want: "1.     wide padding\nlazy\n",
		},
		{
			name: "tab-led wide marker padding keeps item code lines separate",
			src:  "-\t\tcode\n\n\t\tmore\n\t\tlines\n",
			want: "-\t\tcode\n\n\t\tmore\n\t\tlines\n",
		},
		{
			name: "tab then spaces wide marker padding keeps item code lines separate",
			src:  "-\t  code\n\n      more\n      lines\n",
			want: "-\t  code\n\n      more\n      lines\n",
		},
		{
			name: "tab-led wide padding leaves outside code at the marker column alone",
			src:  "100.\t  code\n\n    more\n    lines\n",
			want: "100.\t  code\n\n    more\n    lines\n",
		},
		{
			name: "tab straddling the content column keeps item code lines separate",
			src:  "- Intro\n\n\t  code\n\t  more\n",
			want: "- Intro\n\n\t  code\n\t  more\n",
		},
		{
			name: "tab-indented fence after a blank in a wide item keeps its body",
			src:  "100. Intro\n\n     \t~~~\n     a\n     b\n     ~~~\n",
			want: "100. Intro\n\n     \t~~~\n     a\n     b\n     ~~~\n",
		},
		{
			name: "tab-indented fence after a blank in a bullet item keeps its body",
			src:  "- Intro\n\n  \t~~~\n  a\n  b\n  ~~~\n",
			want: "- Intro\n\n  \t~~~\n  a\n  b\n  ~~~\n",
		},
		{
			name: "tab inside an item fence does not end the fence",
			src:  "- Intro\n\n  ~~~\n\tcode\n  more\n  lines\n  ~~~\n",
			want: "- Intro\n\n  ~~~\n\tcode\n  more\n  lines\n  ~~~\n",
		},
		{
			name: "tab-nested outline without blanks keeps its items",
			src:  "- parent\n\t- child\n\t\t- grandchild\n\t- sibling\n",
			want: "- parent\n\t- child\n\t\t- grandchild\n\t- sibling\n",
		},
		{
			name: "tab-indented prose after a blank still joins",
			src:  "- a\n\n\tb\n\tc\n- d\n",
			want: "- a\n\n\tb c\n- d\n",
		},
		{
			name: "quote after a blank in an item keeps its lazy continuation",
			src:  "- Intro\n\n  > alpha\nbeta\n",
			want: "- Intro\n\n  > alpha beta\n",
		},
		{
			name: "quote in an item opener paragraph keeps its lazy continuation",
			src:  "- Intro\n  > alpha\nbeta\n",
			want: "- Intro\n  > alpha beta\n",
		},
		{
			name: "outside code after a nested heading item stays separate",
			src:  "100. Intro\n\n     2. # Heading\n    a\n    b\n",
			want: "100. Intro\n\n     2. # Heading\n    a\n    b\n",
		},
		{
			name: "nested item after a blank keeps its lazy continuation",
			src:  "- a\n\n  - b\nlazy\n",
			want: "- a\n\n  - b lazy\n",
		},
		{
			name: "type-7 html mid-paragraph keeps lazy continuation open",
			src:  "- Intro\n\n  first\n  <span>\nlast\n",
			want: "- Intro\n\n  first <span> last\n",
		},
		{
			name: "type-7 html in the opener paragraph keeps lazy continuation open",
			src:  "- first\n  <span>\nlast\n",
			want: "- first <span> last\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := UnfurlBytes([]byte(tt.src))
			if err != nil {
				t.Fatalf("UnfurlBytes returned error: %v", err)
			}
			if string(got) != tt.want {
				t.Fatalf("output mismatch:\nwant %q\n got %q", tt.want, string(got))
			}
		})
	}
}
