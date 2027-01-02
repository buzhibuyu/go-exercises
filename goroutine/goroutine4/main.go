package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func Worker(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			fmt.Println("Worker 退出")
			return
		case <-time.After(time.Second):
			fmt.Println("正在执行任务")
		}

	}
}

func main() {
	var wg sync.WaitGroup
	ctx, cancel := context.WithTimeout(
		context.Background(),
		2*time.Second,
	)
	defer cancel()
	wg.Add(1)
	go Worker(ctx, &wg)
	wg.Wait()

	fmt.Println("主程序结束")

}
