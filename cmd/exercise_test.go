package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_ParallelCount(t *testing.T) {
	ass := require.New(t)
	var n int64 = 100
	count := ParallelCount(n)
	ass.Equal(n*n, count)
}
