package main

import "fmt"

func chkPlaindrome(str string) bool {
	result := ""
	for i := len(str)-1 ; i>=0;i-- {
		result += string(str[i])
	}
	
	if(str == result) {
		return true 
	}else{
		return false
	}

}

func main() {
	fmt.Println(chkPlaindrome("racecar"))
}