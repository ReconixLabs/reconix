package output

import (
	"encoding/json"
	"fmt"
)

func PrintJSON(results []Result) {

	data, _ := json.MarshalIndent(results, "", " ")

	fmt.Println(string(data))
}