package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_Exercise(t *testing.T) {
	ass := assert.New(t)
	unique := hasUnique([]int64{1, 2, 1})
	ass.False(unique)

	unique = hasUnique([]int64{54, 788, 96112})
	ass.True(unique)
}
