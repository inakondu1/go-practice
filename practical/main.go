package main

import (
	"fmt"
	"os"
	"practical/engin"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run . input.txt output.txt")
		return
	}

	val, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	content := string(val)

	result := engin.HesToDec(content)
	result = engin.Bin(result)
	result = engin.Cap(result)
	result = engin.Lower(result)
	result = engin.Up(result)
	result = engin.FixPunc(result)
	result = engin.FixQuote(result)
	result = engin.FixArticle(result)

	err = os.WriteFile(os.Args[2], []byte(result), 0644)
	if err != nil {
		fmt.Println("Error writing file:", err)
	}
	fmt.Println("successful")
}
