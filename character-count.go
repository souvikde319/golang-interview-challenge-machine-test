package main

import (
	"fmt"
)

func main() {

	str := "banana"
	//create an empty map
	frequency := make(map[rune]int)

	// iterate
	for _, ch := range str {
		frequency[ch]++
	}
	//print result
	for char, count := range frequency {
		fmt.Printf("%c -> %d\n", char, count)

	}

}
