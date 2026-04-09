package output

import "fmt"

func PrintTable(results []Result) {

	for _, r := range results {

		fmt.Printf("%s -> %s\n", r.Type, r.URL)

	}
}