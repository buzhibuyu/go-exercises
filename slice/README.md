
# slice-manage.go
任务：实现一个切片管理程序
要求：
1. 创建一个长度为 3、容量为 5 的整数切片。
2. 初始化三个元素：10、20、30。
3. 打印切片的长度和容量。
4. 追加两个元素：40、50。
5. 修改第一个元素为 100。
6. 删除第二个元素（索引为 1）。
7. 遍历切片，打印所有元素。
8. 最后打印长度和容量。
要求：
- 使用 Go 语言。
- 必须使用 append。
- 删除元素不能使用第三方库。

任务：编写 slice_manager.go
要求：
1. 使用 make([]int, 3, 5) 创建切片。
2. 初始化三个元素：10、20、30。
3. 打印切片的 len 和 cap。
4. 使用 append 添加 40、50。
5. 将第一个元素修改为 100。
6. 删除索引为 1 的元素。
   - 必须使用 append(nums[:1], nums[2:]...)。
7. 使用 range 遍历切片。
8. 打印最终切片、len 和 cap。

任务：学生成绩管理程序
你需要独立实现：
func addScore(scores []int, score int) []int

func deleteScore(scores []int, index int) ([]int, error)

func updateScore(scores []int, index int, score int) error

func printScores(scores []int)


验收要求：
- 新增成绩，支持追加多个成绩。
- 删除指定下标。
- 修改指定下标。
- 打印全部成绩。
- 负数下标、越界下标要正确处理。
- 删除最后一个元素也要正确处理。
建议测试：
scores := []int{80, 90, 75}

scores = addScore(scores, 100)
fmt.Println(scores)

err := deleteScore(scores, 1)
fmt.Println(err, scores)

err = updateScore(scores, 0, 95)
fmt.Println(err, scores)

printScores(scores)