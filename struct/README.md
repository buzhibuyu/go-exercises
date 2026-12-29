定义一个 Employee 结构体，包含：
- Name：姓名
- Age：年龄
- Salary：工资
- Department：部门
- Active：是否在职
要求：
1. 创建两个员工。
2. 第一个使用字段名初始化。
3. 第二个使用 var 声明后逐个赋值。
4. 再创建一个没有初始化的员工。
5. 打印三个员工的信息。

定义：
1. Address 结构体：包含 City string。
2. User 结构体：包含 Name string、Address Address、Scores []int。
3. 定义 modifyUser 函数，接收 *User 参数。
4. 在函数中：
   - 将城市修改为南京。
   - 将姓名修改为李四。
   - 将 Scores 第一个元素修改为 99。
   - 使用 append 追加一个成绩 110。
5. 在 main 中创建用户，调用函数，然后打印用户的全部信息。