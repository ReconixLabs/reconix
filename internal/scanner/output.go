package scanner

import (
	"fmt"
	"io"
	"os"
)

var diagnosticOutput io.Writer = os.Stdout

func SetOutput(output io.Writer)          { diagnosticOutput = output }
func Println(values ...any)               { _, _ = fmt.Fprintln(diagnosticOutput, values...) }
func Printf(format string, values ...any) { _, _ = fmt.Fprintf(diagnosticOutput, format, values...) }
