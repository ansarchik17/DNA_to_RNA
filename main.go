package main

import (
	"fmt"
	"strings"
)

func main() {
	result := DNAtoRNA("GCAT")
	fmt.Println(result)
}

func DNAtoRNA(dna string) string {
	result := strings.ReplaceAll(dna, "T", "U")
	return result
}
