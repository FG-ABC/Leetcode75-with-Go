package main

import (
	"fmt"
	"strings"
)

func main() {
	var word1 string = "ABCD"
	var word2 string = "ABCABC"
	fmt.Println(gcdOfStrings(word1, word2))
}

func gcdOfStrings(str1 string, str2 string) string {
	len1 := len(str1)
	len2 := len(str2)
	minLen := min(len1, len2)

	output := ""
	test := ""

	for i := 1; i <= minLen; i++ {
		test += string(str1[i-1])
		if checkGCD(str1, test) && checkGCD(str2, test) {
			output = test
		}
	}

	return output
}

func checkGCD(str string, input string) bool {
	strLen := len(str)
	inpLen := len(input)

	if strLen%inpLen == 0 {
		multiplier := strLen / inpLen

		if strings.Repeat(input, multiplier) == str {
			return true
		}
	}
	return false
}

// 1071. Greatest Common Divisor of Strings
// For two strings s and t, we say "t divides s" if and only if s = t + t + t + ... + t + t (i.e., t is concatenated with itself one or more times).

// Given two strings str1 and str2, return the largest string x such that x divides both str1 and str2.

// Example 1:

// Input: str1 = "ABCABC", str2 = "ABC"
// Output: "ABC"
// Example 2:

// Input: str1 = "ABABAB", str2 = "ABAB"
// Output: "AB"
// Example 3:

// Input: str1 = "LEET", str2 = "CODE"
// Output: ""

// Constraints:

// 1 <= str1.length, str2.length <= 1000
// str1 and str2 consist of English uppercase letters.
