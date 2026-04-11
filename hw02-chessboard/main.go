package main

import (
	"fmt"
	"strings"
)

func main() {
	var first, second strings.Builder // needed lines
	var size int                      // chessboard size

	fmt.Println("Enter the desired size for a chessboard:")

	_, err := fmt.Scanf("%d", &size)

	if err != nil {
		fmt.Println("Entered input is invalid:", err)
		return
	}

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
