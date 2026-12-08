package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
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
