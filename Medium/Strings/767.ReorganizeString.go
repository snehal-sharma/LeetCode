// https://leetcode.com/problems/reorganize-string/description/

package main

import "fmt"

func ReorganizeString(s string) string {

	runes := []rune(s)
	var maxChar rune
	maxCount := 0
	var runeMap map[rune]int
	runeMap = make(map[rune]int, len(runes))
	for i := 0; i < len(runes); i++ {
		runeMap[runes[i]]++
		count := runeMap[runes[i]]
		if count > maxCount {
			maxCount = count
			maxChar = runes[i]
		}
	}

	if maxCount > (len(runes)+1)/2 {
		return ""
	}
	i := 0
	result := make([]rune, len(runes))
	for j := 0; j < maxCount; j++ {
		result[i] = maxChar
		i += 2
		fmt.Println(string(result))
		if i >= len(runes) {
			i = 1
		}
	}

	for char, count := range runeMap {
		if char == maxChar {
			continue
		}
		for j := 0; j < count; j++ {
			result[i] = char
			i += 2
			if i >= len(runes) {
				i = 1
			}
		}
	}

	return string(result)

}

func main() {
	s := "babaa"
	finalStr := ReorganizeString(s)
	fmt.Println("Final String :", finalStr)
}
