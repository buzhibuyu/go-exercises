package main

import (
	"fmt"
	"sync"
)

func main() {

	m := make(map[int]int)
	var wg sync.WaitGroup
	var mu sync.Mutex

	for i := range 10 {
		wg.Add(1)
		go func(i int) {
			mu.Lock()
			m[i] = i * 10
			mu.Unlock()
			wg.Done()
		}(i)
	}
	wg.Wait()
	fmt.Println(len(m))
}
