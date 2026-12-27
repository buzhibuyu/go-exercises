package main

import (
	"fmt"
	"sync"
)

func main() {
	m := make(map[int]int)

	var wg sync.WaitGroup
	var mu sync.Mutex

	for i := 1; i <= 20; i++ {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()
			mu.Lock()
			defer mu.Unlock()
			m[i] = i * i

		}(i)

		

	}
	wg.Wait()

	fmt.Println(len(m))
	fmt.Println(m[5])
	fmt.Println(m[10])
}
