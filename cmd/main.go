package main

import (
	"slices"
	"sync"
	"sync/atomic"
)

func main() {

}

type Usage struct {
	day      int64
	cluster  int64
	usedGPUs int64
}

func buildClusters(clusters []int64, nbrOfDays int64) [][]int64 {
	if len(clusters) == 0 {
		return nil
	}
	if nbrOfDays < 0 {
		return nil
	}
	machines := make([][]int64, 0, nbrOfDays)
	for range nbrOfDays {
		machines = append(machines, slices.Clone(clusters))
	}
	return machines
}

func withUsages(clusters []int64, nbrOfDays int64, usages []Usage) [][]int64 {
	if len(clusters) == 0 {
		return nil
	}
	if nbrOfDays < 0 {
		return nil
	}

	output := make([][]int64, nbrOfDays)
	for day := range nbrOfDays {
		output[day] = slices.Clone(clusters)
	}
	for _, usage := range usages {
		output[usage.day][usage.cluster] -= usage.usedGPUs
	}
	return output
}

func optimizeGPUs(clusters []int64, nbrOfDays int64, usages []Usage) int64 {
	matrix := withUsages(clusters, nbrOfDays, usages)
	var result int64
	for _, c := range matrix {
		var maxGpusPerLine int64
		for _, availableGPUs := range c {
			if availableGPUs > maxGpusPerLine {
				maxGpusPerLine = availableGPUs
			}
		}
		result += maxGpusPerLine
	}
	return result
}

type TotalKey struct {
	changes      int
	clusterIndex int
	day          int
}

func findTotal(clusters []int64, nbrOfDays int64, usages []Usage, changes int) int64 {
	matrix := withUsages(clusters, nbrOfDays, usages)
	var total atomic.Int64
	totals := make(map[TotalKey]int64)
	mu := sync.Mutex{}
	wg := sync.WaitGroup{}
	for i := range len(clusters) {
		wg.Go(func() {
			t := calculateTotal(matrix, changes, i, 0, totals, &mu)
			total.Store(max(total.Load(), t))
		})
	}
	wg.Wait()
	return total.Load()
}

func calculateTotal(matrix [][]int64, changes int, i, day int, totals map[TotalKey]int64, mu *sync.Mutex) int64 {
	if day >= len(matrix) {
		return 0
	}

	key := TotalKey{changes, i, day}

	mu.Lock()
	if total, ok := totals[key]; ok {
		mu.Unlock()
		return total
	}
	mu.Unlock()

	currentLine := matrix[day]
	if changes == 0 {
		result := currentLine[i] + calculateTotal(matrix, 0, i, day+1, totals, mu)
		mu.Lock()
		totals[key] = result
		mu.Unlock()
		return result
	}

	var bestTotal int64
	for clusterIndex, availableGpus := range currentLine {
		nextChanges := changes
		if clusterIndex != i {
			nextChanges--
		}
		bestFromTomorrow := calculateTotal(matrix, nextChanges, clusterIndex, day+1, totals, mu)
		candidate := availableGpus + bestFromTomorrow
		bestTotal = max(bestTotal, candidate)
	}
	mu.Lock()
	totals[key] = bestTotal
	mu.Unlock()
	return bestTotal
}
