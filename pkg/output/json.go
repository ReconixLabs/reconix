package output

import "io"

// WriteJSON writes results as JSON to the provided writer.
func WriteJSON(w io.Writer, data interface{}) error {
	// TODO: marshal data to JSON and write to w
	return nil
}
