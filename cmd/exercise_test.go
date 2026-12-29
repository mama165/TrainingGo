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
		changes       int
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
		req.Equalf(sample.expectedTotal, total, "changes: %d, total: %d", sample.changes, sample.expectedTotal)
	}
}

func Test_Find_Total_Example_2(t *testing.T) {
	req := require.New(t)
	clusters := []int64{9, 5}
	usages := []Usage{
		{0, 0, 4},
		{0, 1, 1},
		{1, 0, 5},
		{2, 1, 4},
	}

	table := []struct {
		changes       int
		expectedTotal int64
	}{
		{changes: 0, expectedTotal: 18},
		{changes: 1, expectedTotal: 18},
		{changes: 2, expectedTotal: 19},
	}

	for _, sample := range table {
		total := findTotal(clusters, 3, usages, sample.changes)
		req.Equalf(sample.expectedTotal, total, "changes: %d", sample.changes)
	}
}
