# Hard-wrapped prose

This paragraph was written in an editor that wraps at seventy-two columns,
so every line of its source ends early. The viewer joins those lines into
one paragraph and wraps it once, at the window's width, so it reads the
same in a narrow split as in a full-screen window, with no ragged edge.

A second paragraph, wrapped much narrower,
at about forty columns,
which used to come out as a column of
short lines down the left of the screen.

Status, as written in a chat message:
• the viewer joins wrapped lines
• lines that start with a bullet stay on their own line,
  and their wrapped continuation joins them
◦ so do hollow bullets
▪ and square ones

A line that ends in two spaces  
keeps its break, as Markdown says.

## Lists, quotes and code stay as they are

- A list item whose text was hard-wrapped at seventy-two columns in the
  source, so its continuation line joins it.
- A short item.
  1. A nested, numbered item.
  2. Another one.

> A quote, also hard-wrapped in the source, keeps the quote bar on every
> line it wraps to.

```go
// Code keeps its line breaks:
func main() {
	fmt.Println("one line")
	fmt.Println("another line")
}
```
