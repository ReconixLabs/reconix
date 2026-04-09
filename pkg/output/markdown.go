package output

import "fmt"

func PrintMarkdown(results []Result) {

	fmt.Println("| Type | URL |")
	fmt.Println("|------|-----|")

	for _, r := range results {

		fmt.Printf("| %s | %s |\n", r.Type, r.URL)

	}
}