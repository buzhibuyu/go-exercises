package main

import (
	"fmt"
	"sync"
)

func main() {
	m := make(map[string]int)
	var wg sync.WaitGroup
	var mu sync.Mutex

	for i := 1; i <= 10; i++ {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()
			mu.Lock()
			defer mu.Unlock()
			m["user"+fmt.Sprint(i)] = i * i
		}(i)

		
	}
	wg.Wait()
	fmt.Println(len(m))
}
