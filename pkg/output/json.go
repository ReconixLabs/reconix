package output

import (
	"encoding/json"
	"io"
	"os"
)

func PrintJSON(results []Result) {
	_ = WriteJSON(os.Stdout, results)
}

// WriteJSON writes one newline-terminated JSON value to the supplied stream.
func WriteJSON(w io.Writer, value any) error {
	return json.NewEncoder(w).Encode(value)
}
