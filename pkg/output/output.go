package output

import "io"

// Result represents a single structured scan result.
type Result interface{}

// Formatter defines a unified interface for output formatters.
type Formatter interface {
	Print(w io.Writer, results []Result) error
}
