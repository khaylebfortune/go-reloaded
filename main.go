package main

import (
	"fmt"
	"os"
)

func main() {
	// os.Args holds command-line arguments
	// os.Args[0] = program name (e.g. ".")
	// os.Args[1] = input file  (e.g. "sample.txt")
	// os.Args[2] = output file (e.g. "result.txt")
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . <input_file> <output_file>")
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	// Read the entire input file into memory as a byte slice
	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error reading input file:", err)
		return
	}

	// Convert bytes to string, run all transformations, get result back
	text := string(data)
	result := processText(text)

	// Write the result to the output file
	// 0644 = owner can read+write, everyone else can read
	err = os.WriteFile(outputFile, []byte(result), 0644)
	if err != nil {
		fmt.Println("Error writing output file:", err)
		return
	}
}

// processText is our pipeline. It runs each transformation in order.
// ORDER MATTERS:
//  1. Hex/Bin first — converts numbers before any text formatting
//  2. Case changes — (up), (low), (cap) modify words
//  3. Punctuation — fixes spacing around . , ! ? : ;
//  4. Quotes — fixes spacing inside ' ... '
//  5. Articles — "a" becomes "an" before vowels/h (must be LAST
//     because earlier steps might change words)
func processText(text string) string {
	text = applyHexBin(text)
	text = applyCase(text)
	text = fixPunctuation(text)
	text = fixQuotes(text)
	text = fixArticles(text)
	return text
}
