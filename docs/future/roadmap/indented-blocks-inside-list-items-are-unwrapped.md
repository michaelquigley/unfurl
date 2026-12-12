---
title: indented blocks inside list items are unwrapped
state: building
created: 2026-12-09
tags: [defect]
---

`unfurl -i` treats content indented under a list item as soft-wrapped paragraph text and collapses it. A table nested in a list item comes out as one line, and an indented continuation paragraph swallows the list items that follow it. Both break the promise that tables and structure pass through byte-for-byte, in a tool every agent runs unconditionally after editing. Make indented content inside list items obey the same rules as top-level content: a table stays a table, and a line that opens a list item is never joined to the line before it.

## Discussion

Found on llm-gateway's `docs/current/providers.md` at `e879796`, where a prefix table under step 2 of a numbered list became `| Prefix | Provider | |---|---| | ...` and step 3 was joined onto the end of step 2. Both reproduce from scratch with the installed binary.

A table inside a list item, numbered or bulleted. A top-level table in the same file is untouched.

```markdown
2. Hosted by prefix:

   | Prefix | Provider |
   |---|---|
   | `gpt-*` | OpenAI |
```

becomes

```markdown
2. Hosted by prefix:

   | Prefix | Provider | |---|---| | `gpt-*` | OpenAI |
```

A continuation paragraph inside a list item, followed by the next item with no blank line between:

```markdown
2. Second step:

   Continuation paragraph inside item two.
3. Third step.
4. Fourth step.
```

becomes

```markdown
2. Second step:

   Continuation paragraph inside item two. 3. Third step. 4. Fourth step.
```

With a blank line before `3.` the list survives. GitHub renders the original as a four-item list, so this is not a lazy continuation line.

The likely common cause is that block detection runs on unindented lines only, so anything carrying a list item's indentation falls through to the paragraph joiner. Fixtures for both cases belong in the test suite, as must-not-change files that fail if `unfurl` touches them.
