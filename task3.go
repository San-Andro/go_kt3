package main

import (
	"fmt"
	"sync"
)

func main() {
	m := make(map[int]int)
	var mu sync.Mutex
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(val int) {
			defer wg.Done()
			mu.Lock()
			m[val] = val * val
			mu.Unlock()
		}(i)
	}

	wg.Wait()

	fmt.Println("Map contents:")
	for k, v := range m {
		fmt.Printf("%d: %d\n", k, v)
	}
}

