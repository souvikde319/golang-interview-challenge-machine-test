
//Q: Reverse string of input 

package main

import "fmt"


func reverseString(str string) string {
	result := ""

	// start form the last character
	for i := len(str)-1; i>=0; i-- {
		result += string(str[i])
	}
	return result
}

func main() {
	fmt.Println(reverseString("golang"))
}