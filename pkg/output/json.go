package output

import "io"

// JSONFormatter writes results as JSON to the provided writer.
type JSONFormatter struct{}

// Print marshals results to JSON and writes them to the writer.
func (f JSONFormatter) Print(w io.Writer, results []Result) error {
	// TODO: marshal results to JSON and write to w
	return nil
}
