package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Has_Duplicates(t *testing.T) {
	ass := assert.New(t)
	found := hasDuplicates([]int64{1, 2, 1})
	ass.True(found)

	found = hasDuplicates([]int64{54, 788, 96112})
	ass.False(found)

	found = hasDuplicates(nil)
	ass.False(found)
}

func Test_Count_Occurrences(t *testing.T) {
	ass := assert.New(t)
	occurrences := countOccurrences([]string{"home", "desktop", "home"})
	expected := map[string]int64{"home": 2, "desktop": 1}
	ass.Equal(expected, occurrences)

	occurrences = countOccurrences(nil)
	ass.Empty(occurrences)
}

func Test_Is_Palindrome(t *testing.T) {
	ass := require.New(t)
	ass.True(isPalindrome("kayak"))
	ass.True(isPalindrome("zzdfzetggtezfdzz"))
	ass.True(isPalindrome(""))
	ass.True(isPalindrome("été"))
	ass.False(isPalindrome("pjfdbh"))
}

func Test_Two_Sum(t *testing.T) {
	ass := require.New(t)

	actual, ok := twoSum(nil, 8)
	ass.False(ok)
	ass.Nil(actual)

	actual, ok = twoSum([]int64{1, 2, 8, 6}, 8)
	expected := []int{1, 3}
	ass.True(ok)
	ass.Equal(expected, actual)

	actual, ok = twoSum([]int64{3, 67, 0, 34, 1, 32}, 1)
	expected = []int{2, 4}
	ass.True(ok)
	ass.Equal(expected, actual)

	actual, ok = twoSum([]int64{0, 3}, 0)
	ass.False(ok)
	ass.Nil(actual)

	actual, ok = twoSum([]int64{522, 71, 30, 2}, 3)
	ass.False(ok)
	ass.Nil(actual)

	actual, ok = twoSum([]int64{5, 3, 5}, 10)
	expected = []int{0, 2}
	ass.True(ok)
	ass.Equal(expected, actual)

	actual, ok = twoSum([]int64{2, 2, 4}, 6)
	expected = []int{1, 2}
	ass.True(ok)
	ass.Equal(expected, actual)

	actual, ok = twoSum([]int64{5, 25, 685, 36, 4442}, 10)
	ass.False(ok)
	ass.Nil(actual)

	actual, ok = twoSum([]int64{-1, 2, 3, 98}, 2)
	expected = []int{0, 2}
	ass.True(ok)
	ass.Equal(expected, actual)
}
