需求：
1. 定义一个 getUser 函数。
2. 接收一个 id int 参数。
3. 返回两个值：用户名 string 和错误 error。
4. 当 ID 等于 1 时，返回 "张三" 和 nil。
5. 当 ID 不等于 1 时，返回空字符串和 "用户不存在" 错误。
6. 在 main 中调用函数。
7. 判断错误，如果有错误就打印错误并退出；没有错误就打印用户名。

要求：
1. ID 为 1，返回张三。
2. ID 为 2，返回李四。
3. 其他 ID，使用 fmt.Errorf 返回错误。
4. 在 main 中使用一个循环，分别查询 1、2、3。
5. 每次查询都独立判断错误，不能因为一次查询失败就结束整个循环。

请你独立实现下面的代码：
var ErrInvalidAge = errors.New("年龄不合法")

func checkAge(age int) error {
    // 年龄小于 0，返回包装后的 ErrInvalidAge
    // 其他情况返回 nil
}


main 中需要完成：
1. 调用 checkAge(-1)。
2. 打印错误信息。
3. 使用 errors.Is 判断是否为 ErrInvalidAge。
4. 再调用 checkAge(20)，验证正常情况。

要求：
1. 实现 Error() 方法。
2. 创建一个 AppError，Code 为 4001，Message 为 "用户不存在"。
3. 使用 fmt.Errorf 和 %w 包装错误，增加 "查询用户失败" 的上下文。
4. 使用 errors.As 获取原始 AppError。
5. 打印错误编码和错误信息。

请从空白文件开始，独立完成：
1. 定义 AppError。
2. 实现 Error() 方法。
3. 创建一个 Code 为 4001、Message 为 "用户不存在" 的错误。
4. 使用 %w 包装错误。
5. 使用 errors.As 提取原始错误。
6. 打印错误编码和错误信息。


假设用户登录时，可能出现两种错误：
- 用户不存在：错误码 4001。
- 密码错误：错误码 4002。
请你自己完成：
1. 定义 AppError，包含 Code 和 Message。
2. 实现 Error() string。
3. 定义两个错误变量，分别代表用户不存在和密码错误。
4. 用 %w 包装其中一个错误。
5. 使用 errors.Is() 判断是否为用户不存在。
6. 使用 errors.As() 提取 AppError，打印错误码。

练习一：独立编写
请你自己编写一个完整的 Go 程序，满足以下要求：
1. 定义一个 AppError 结构体，包含：
   - Code int
   - Message string
2. 实现 Error() 方法。
3. 定义一个错误变量 ErrUserNotFound。
4. 编写 getUser(id int) error 函数：
   - id == 0，返回包装后的 ErrUserNotFound。
   - id == 1，返回包装后的 AppError，Code 为 5001，Message 为 "database error"。
   - 其他情况返回 nil。
5. 在 main 中分别测试 id == 0 和 id == 1：
   - 使用 errors.Is 判断是否为 ErrUserNotFound。
   - 使用 errors.As 提取 AppError 并打印 Code、Message。