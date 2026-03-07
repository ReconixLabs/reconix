package output

import "io"

// TableFormatter writes results as a human-readable table.
type TableFormatter struct{}

// Print renders results as a table and writes them to the writer.
func (f TableFormatter) Print(w io.Writer, results []Result) error {
	// TODO: render results as a table and write to w
	return nil
}
