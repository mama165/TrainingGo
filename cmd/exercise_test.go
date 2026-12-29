package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Exercise(t *testing.T) {
	req := require.New(t)
	output := buildClusters([]int64{4, 6}, 2)
	expected := [][]int64{{4, 6}, {4, 6}}
	req.Equal(expected, output)
}

func Test_With_Usages(t *testing.T) {
	req := require.New(t)
	usages := []Usage{
		{2, 0, 2},
		{0, 1, 13},
		{1, 1, 8},
		{2, 1, 2},
		{0, 0, 5},
	}
	output := withUsages([]int64{10, 20}, 3, usages)
	expected := [][]int64{{5, 7}, {10, 12}, {8, 18}}
	req.Equal(expected, output)
}

func Test_Optimal(t *testing.T) {
	req := require.New(t)
	usages := []Usage{
		{2, 0, 2},
		{0, 1, 13},
		{1, 1, 8},
		{2, 1, 2},
		{0, 0, 5},
	}
	output := optimizeGPUs([]int64{10, 20}, 3, usages)
	expected := int64(7 + 12 + 18)
	req.Equal(expected, output)

}

func Test_Find_Total(t *testing.T) {
	req := require.New(t)
	clusters := []int64{10, 20}
	usages := []Usage{
		{0, 1, 15},
		{1, 0, 8},
		{2, 1, 15},
		{3, 0, 8},
	}

	table := []struct {
		changes       int64
		expectedTotal int64
	}{
		{
			changes:       0,
			expectedTotal: 50,
		},
		{
			changes:       1,
			expectedTotal: 55,
		},
		{
			changes:       2,
			expectedTotal: 55,
		},
		{
			changes:       3,
			expectedTotal: 60,
		},
	}

	for _, sample := range table {
		total := findTotal(clusters, 4, usages, sample.changes)
		req.Equal(sample.expectedTotal, total)
	}
}
