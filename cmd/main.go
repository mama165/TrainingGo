package main

import "strings"

func main() {

}

func hasDuplicates(ids []int64) bool {
	m := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if _, ok := m[id]; !ok {
			m[id] = struct{}{}
			continue
		}
		return true
	}
	return false
}

func countOccurrences(values []string) map[string]int64 {
	m := make(map[string]int64)
	for _, v := range values {
		m[v]++
	}
	return m
}

func isPalindrome(word string) bool {
	sanitizedWord := strings.TrimSpace(word)
	letters := []rune(sanitizedWord)
	for i := range letters {
		if i+1 >= len(letters)-i {
			return true
		}
		if letters[i] != letters[len(letters)-1-i] {
			return false
		}
	}
	return true
}

// find indexes i,j where target = values[i]+values[j]
// i can't be equal to j
// Return false if no result
// First match only
// Positive and negative integers
func twoSum(integers []int64, target int64) ([]int, bool) {
	if len(integers) == 0 {
		return nil, false
	}
	m := make(map[int64]int)
	for j, v := range integers {
		if i, ok := m[v]; ok {
			return []int{i, j}, true
		}
		remaining := target - v
		m[remaining] = j
	}
	return nil, false
}
