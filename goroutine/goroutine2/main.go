package main

import (
	"fmt"
	"sync"
)

func main() {
	var count int
	var wg sync.WaitGroup
	var mu sync.Mutex

	for i:= 1;i<=1000;i++{
		wg.Add(1)
		go func (i int)  {
			defer wg.Done()
			mu.Lock()
			defer mu.Unlock()
			count++
			
		}(i)
	}
	wg.Wait()
	fmt.Println(count)
}