// Kinda Works but needs to be fixed for Proper Implementation

package main

import (
	"fmt"
	"strings"
)

func RearrangeStrings(s string) string {
	str := strings.Split(s, "")
	left := 0
	var strMap map[string]int
	strMap = make(map[string]int, len(str))
	for i := 0; i < len(str); i++ {
		strMap[str[i]]++
		if strMap[str[i]] > (len(str)+1)/2 {
			return ""
		}
	}
	for left < len(str)-2 {
		right := left + 1
		for str[left] == str[right] {
			right++
		}
		str[left+1], str[right] = str[right], str[left+1]
		left++
	}
	return strings.Join(str, "")

}
func main() {
	stringMain := "vvvlo"
	finalString := RearrangeStrings(stringMain)
	fmt.Println("Final String :", finalString)
}
