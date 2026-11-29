package main

import (
	"fmt"
	"sync"
)

func main() {
	processUnique([]int{10, 20, 10, 30, 20, 10})
}

func processUnique(nums []int) {
	var visited sync.Map
	var wg sync.WaitGroup
	for _, num := range nums {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, loaded := visited.LoadOrStore(num, true)
			if !loaded {
				fmt.Printf("processing %d \n", num)
			}
		}()
	}
	wg.Wait()
}
