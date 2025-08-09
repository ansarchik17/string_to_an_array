package main

import (
	"fmt"
	"strings"
)

func main() {
	result := "Ansar is the best"
	output := StringToArray(result)
	fmt.Printf("%q\n", output)
}

func StringToArray(str string) []string {
	str = strings.TrimSpace(str)
	return strings.Fields(str)
}
