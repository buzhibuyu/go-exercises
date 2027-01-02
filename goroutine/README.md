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

你需要实现一个并发任务统计系统，统计：
1. 总共完成了多少个任务。
2. 每个用户分别完成了多少个任务。
3. 系统初始化代码只能执行一次。
4. 所有任务完成后，输出统计结果。
二、具体要求
任务 1：并发执行
创建 1000 个 Goroutine，每个 Goroutine 执行一次任务。

使用 sync.WaitGroup 等待所有任务完成。
任务 2：原子计数
使用：
var total atomic.Int64


每完成一个任务，原子地增加 1。
任务 3：用户任务统计
使用：
var userStats sync.Map


Key 是用户 ID，Value 是该用户完成的任务数量。

要求：使用 CAS 或其他并发安全方式，保证计数正确，不能出现丢失更新。

提示：sync.Map 本身并不意味着其中存放的计数值也自动具备并发安全性。
任务 4：只初始化一次
使用：
var once sync.Once


保证初始化提示只打印一次：
CodeLevel 并发任务系统初始化成功


任务 5：最终统计
所有 Goroutine 完成后，打印：
总任务数：1000
用户数量：10

实战目标：实现一个支持超时取消的 Worker。

要求：
1. 创建一个 Worker Goroutine。
2. Worker 每隔一秒处理一次任务。
3. 使用 Context 控制 Worker 退出。
4. 两秒后自动取消任务。
5. 使用 WaitGroup 等待 Worker 退出。