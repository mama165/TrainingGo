package main

import "strings"

func main() {

}

func hasUnique(ids []int64) bool {
	m := make(map[int64]struct{})
	for _, id := range ids {
		if _, ok := m[id]; !ok {
			m[id] = struct{}{}
			continue
		}
		return false
	}
	return true
}

func countOccurrences(values []string) map[string]int64 {
	m := make(map[string]int64)
	for _, v := range values {
		if _, ok := m[v]; ok {
			m[v]++
			continue
		}
		m[v] = 1
	}
	return m
}

func isPalindrome(word string) bool {
	word = strings.TrimSpace(word)
	letters := []rune(word)
	for i := 0; i < len(word); i++ {
		if i+1 >= len(word)-i {
			return true
		}
		if letters[i] != letters[len(word)-1-i] {
			return false
		}
	}
	return true
}
