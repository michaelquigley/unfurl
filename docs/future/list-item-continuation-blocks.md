# Blocks after a blank line in a list item

A numbered procedure can put a table or a second paragraph under a step. An author running `unfurl -i` should be able to unwrap the explanation and keep the procedure intact. Today a blank line ends unfurl's record of the item too early. A table can collapse onto one line, or step 3 can become the last sentence of step 2. The [roadmap card](roadmap/indented-blocks-inside-list-items-are-unwrapped.md) records both inputs and the damage.

## Behavior

A blank line ends a paragraph. A list item with content continues across one or more blanks when the next block reaches the item's content column. Tables and fenced code there keep every source byte. A second paragraph reflows with its indentation and deliberate hard breaks intact. The next item starts on its own line even when it immediately follows that paragraph.

For example, the only edit in this procedure is to join “every request” and “uses a prefix.”

```markdown
2. Choose the provider.

   In hosted mode every request
   uses a prefix.
3. Send the request.
```

After a blank, prose that falls short of the content column starts outside the item. An already open paragraph can still take an unindented continuation. Preserve the separator lines, including any spaces or tabs.

## Seam census

The list-item grouper owns this decision. Its existing recursive grouping path already recognizes blocks inside the item and saves their source prefixes for emission.

## Deferred (and why)

Both failures follow from losing the item at the blank. Use the existing indentation and block rules. Revisit tab handling, nested quote parsing or tracking open literal blocks across containers if the repair introduces a regression or a real document exposes a separate failure.
