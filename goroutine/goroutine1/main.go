package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	for i:=1;i<=3;i++{
		wg.Add(1)
		go func (i int)  {
			defer wg.Done()
			fmt.Printf("任务%v",i)
		}(i)
	}
	wg.Wait()

	fmt.Println("所有任务执行完毕")

}
