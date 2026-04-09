package main

import (
	"fmt"
	"strings"
)

func main() {
	const size int = 8                // chessboard size
	var first, second strings.Builder // needed lines

	for range size / 2 {
		first.WriteRune('#')
		first.WriteRune(' ')
		second.WriteRune(' ')
		second.WriteRune('#')
	}

	if size%2 == 1 { // add the last rune for size in odd number

		first.WriteRune('#')
		second.WriteRune(' ')
	}

	for range size / 2 {
		fmt.Println(first.String())
		fmt.Println(second.String())
	}

	if size%2 == 1 {
		fmt.Println(first.String()) // add the last line for size in odd number
	}
}
