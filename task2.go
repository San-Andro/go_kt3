package main

import (
	"fmt"
	"sync"
)

func main() {
	numbers := []int{2, 4, 6, 8, 10}
	results := make(chan int, len(numbers))
	var wg sync.WaitGroup

	for _, n := range numbers {
		wg.Add(1)
		go func(num int) {
			defer wg.Done()
			results <- num * num
		}(n)
	}

	// Close channel once all goroutines are done
	go func() {
		wg.Wait()
		close(results)
	}()

	totalSum := 0
	for res := range results {
		totalSum += res
	}

	fmt.Printf("Total sum of squares: %d\n", totalSum)
}

