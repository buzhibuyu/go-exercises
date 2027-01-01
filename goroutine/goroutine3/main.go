package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var wg sync.WaitGroup
	var total atomic.Int64
	var userStats sync.Map
	var once sync.Once

	for v := 1; v <= 10; v++ {
		for i := 1; i <= 100; i++ {

			wg.Add(1)

			go func(uid, taskId int) {
				defer wg.Done()
				total.Add(1)
				once.Do(func() {
					fmt.Println("CodeLevel 并发任务系统初始化成功")
				})
				counter := new(atomic.Int64)
				actual, _ := userStats.LoadOrStore(uid, counter)
				actual.(*atomic.Int64).Add(1)

			}(v, i)
		}
	}

	wg.Wait()
	var userCount int64
	userStats.Range(func(key, val any) bool {
		userCount++
		return true
	})

	fmt.Printf("总任务数：%d\n", total.Load())
	fmt.Printf("用户数量：%v\n", userCount)

}
