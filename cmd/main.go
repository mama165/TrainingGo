package main

import (
	"slices"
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
	var total int64
	totals := make(map[TotalKey]int64)
	for i := range len(clusters) {
		t := calculateTotal(matrix, changes, i, 0, totals)
		total = max(total, t)
	}
	return total
}

func calculateTotal(matrix [][]int64, changes int, i, day int, totals map[TotalKey]int64) int64 {
	if day >= len(matrix) {
		return 0
	}
	currentLine := matrix[day]
	var totalKey TotalKey
	if changes == 0 {
		totalKey = TotalKey{0, i, day + 1}
		if total, ok := totals[totalKey]; ok {
			return currentLine[i] + total
		}
		bestFromTomorrow := calculateTotal(matrix, 0, i, day+1, totals)
		totals[totalKey] = bestFromTomorrow
		return currentLine[i] + bestFromTomorrow
	}
	var bestTotal int64

	for clusterIndex, availableGpus := range currentLine {
		if clusterIndex == i {
			totalKey = TotalKey{changes, clusterIndex, day + 1}
			if total, ok := totals[totalKey]; ok {
				candidate := availableGpus + total
				bestTotal = max(bestTotal, candidate)
				continue
			}
			bestFromTomorrow := calculateTotal(matrix, changes, clusterIndex, day+1, totals)
			candidate := availableGpus + bestFromTomorrow
			bestTotal = max(bestTotal, candidate)
			totals[totalKey] = bestFromTomorrow
			continue
		}
		totalKey = TotalKey{changes - 1, clusterIndex, day + 1}
		if total, ok := totals[totalKey]; ok {
			candidate := availableGpus + total
			bestTotal = max(bestTotal, candidate)
			continue
		}
		bestFromTomorrow := calculateTotal(matrix, changes-1, clusterIndex, day+1, totals)
		candidate := availableGpus + bestFromTomorrow
		bestTotal = max(bestTotal, candidate)
		totals[totalKey] = bestFromTomorrow
	}
	return bestTotal
}
