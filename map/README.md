任务要求
使用 Go 实现以下功能：
1. 创建一个 map[int]int。
2. 创建一个 sync.WaitGroup。
3. 创建一个 sync.Mutex。
4. 启动 10 个 Goroutine。
5. 每个 Goroutine 将自己的 i 作为 Key，i * 10 作为 Value。
6. 使用互斥锁保护 Map 写入。
7. 使用 defer 确保解锁。
8. 等待所有 Goroutine 执行完成。
9. 打印 Map 长度。