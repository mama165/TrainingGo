package main

import "slices"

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
	for _ = range nbrOfDays {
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
