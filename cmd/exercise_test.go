package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_HasUnique(t *testing.T) {
	ass := assert.New(t)
	unique := hasUnique([]int64{1, 2, 1})
	ass.False(unique)

	unique = hasUnique([]int64{54, 788, 96112})
	ass.True(unique)
}

func Test_Count_Occurrences(t *testing.T) {
	ass := assert.New(t)
	occurrences := countOccurrences([]string{"home", "desktop", "home"})
	expected := map[string]int64{"home": 2, "desktop": 1}
	ass.Equal(expected, occurrences)
}

func Test_Is_Palindrome(t *testing.T) {
	ass := require.New(t)
	ass.True(isPalindrome("kayak"))
	ass.True(isPalindrome("zzdfzetggtezfdzz"))
	ass.True(isPalindrome(""))
}
