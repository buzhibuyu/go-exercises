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

现在请你独立写一个完整程序：
- 创建 map[int]int。
- 使用 sync.RWMutex。
- 启动20个 Goroutine 写入数据。
- 等待所有写入完成。
- 再启动20个 Goroutine 并发读取数据。
- 读取时使用 RLock()。
- 写入时使用 Lock()。
- 最后打印 Map 长度。

要求：
1. 创建一个 map[string]int。
2. 启动10个 Goroutine。
3. 每个 Goroutine 写入一个数据，Key 为自己的编号（例如 "user1"），Value 为编号的平方。
4. 使用 sync.WaitGroup 等待所有 Goroutine。
5. 使用 sync.Mutex 保护 Map 写入。
6. 最后打印 Map 长度。

任务：实现一个安全的用户信息管理器。

要求：
1. 创建 map[int]string。
2. 使用 sync.RWMutex。
3. 实现三个函数：
   - Set(id int, name string)：添加或修改用户。
   - Get(id int) (string, bool)：查询用户。
   - Delete(id int)：删除用户。
4. 使用 10 个 Goroutine 并发写入用户。
5. 使用 10 个 Goroutine 并发读取用户。
6. 使用 sync.WaitGroup 等待所有 Goroutine 完成。
7. 最后打印 Map 中的用户数量。