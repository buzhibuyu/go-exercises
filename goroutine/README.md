要求：
1. 创建一个 sync.WaitGroup。
2. 启动 3 个 Goroutine。
3. 每个 Goroutine 打印自己的任务编号，例如：任务 1、任务 2、任务 3。
4. 每个 Goroutine 完成后调用 Done()。
5. main 必须等待三个任务全部完成。
6. 最后打印：所有任务执行完毕。

要求：
1. 创建一个共享变量 count。
2. 启动 1000 个 Goroutine。
3. 每个 Goroutine 将 count 加 1。
4. 使用 WaitGroup 等待全部任务。
5. 使用 Mutex 保护共享变量。
6. 最终输出必须是 1000。