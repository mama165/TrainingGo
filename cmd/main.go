package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	count := ParallelCount(3)
	fmt.Printf("n %d:,count: %d", 3, count)
}

func ParallelCount(n int64) int64 {
	var count atomic.Int64
	wg := sync.WaitGroup{}
	for range n {
		wg.Go(func() {
			for range n {
				count.Add(1)
			}
		})
	}
	wg.Wait()
	return count.Load()
}
