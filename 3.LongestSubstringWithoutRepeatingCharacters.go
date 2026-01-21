// https://leetcode.com/problems/longest-substring-without-repeating-characters/description/

package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println("Length of the longest Substring : ", lengthOfLongestSubstring("pwwkew"))
}

func lengthOfLongestSubstring(s string) int {
	subStr := strings.Split(s, "")
	start, maxLength := 0, 0
	createdSubstr := make(map[string]int, len(subStr))
	for i := 0; i < len(subStr); i++ {
		value, ok := createdSubstr[subStr[i]]
		if ok && value >= start {
			start = value + 1
		}

		currentLength := i - start + 1
		if currentLength > maxLength {
			maxLength = currentLength
		}
		createdSubstr[subStr[i]] = i
	}
	return maxLength
}
