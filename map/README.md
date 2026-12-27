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

需求：并发计算平方数并保存到 Map。

要求：
1. 创建一个 map[int]int。
2. 启动 20 个 Goroutine。
3. 每个 Goroutine 将自己的数字作为 Key。
4. Value 保存这个数字的平方。
5. 使用 sync.Mutex 保护 Map。
6. 使用 defer 释放锁和通知任务完成。
7. 等待所有 Goroutine 完成。
8. 打印 Map 长度，以及 m[5]、m[10]。