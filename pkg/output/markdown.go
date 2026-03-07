package output

import "io"

// MarkdownFormatter writes results as a Markdown document.
type MarkdownFormatter struct{}

// Print renders results as Markdown and writes them to the writer.
func (f MarkdownFormatter) Print(w io.Writer, results []Result) error {
	// TODO: render results as Markdown and write to w
	return nil
}
