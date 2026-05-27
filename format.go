package main

import "fmt"

func printSymbol(info *SymbolInfo) {
	fmt.Printf("Symbol:        %s\n", info.Symbol)
	fmt.Printf("Location:      %s\n", info.Location)
	fmt.Printf("Category:      %s\n", info.Category)
	fmt.Printf("Signature:     %s\n", info.Signature)
	fmt.Println("Documentation:")
	fmt.Println(indentString(info.Documentation, "  "))
	fmt.Println("")
	fmt.Println("Source:")
	fmt.Printf(indentString(info.Source, "  "))
}

func indentString(s string, indent string) string {
	lines := []rune(s)
	var result []rune
	for i, r := range lines {
		if i == 0 || lines[i-1] == '\n' {
			result = append(result, []rune(indent)...)
		}
		result = append(result, r)
	}
	return string(result)
}
