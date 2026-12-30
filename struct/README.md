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

任务：实现一个用户管理结构体。

要求：
1. 定义 User 结构体，包含 Name 和 Age。
2. 定义值接收者方法 GetName()，返回用户名。
3. 定义指针接收者方法 SetAge(age int)，修改年龄。
4. 定义接口 UserInfo，要求包含 GetName()。
5. 编写 main，创建用户，调用方法，并让用户实现 UserInfo 接口。
6. 输出用户名和修改后的年龄。

实战目标
实现一个简单的员工管理模块：
1. 定义员工结构体 Employee。
2. 定义部门结构体 Department，员工属于某个部门。
3. 使用 Map 保存员工数据。
4. 使用方法实现员工信息修改和查询。
5. 使用接口统一员工信息查询能力。
第一关：定义结构体
先完成下面的需求：

1. 定义 Department
- ID：int
- Name：string
2. 定义 Employee
- ID：int
- Name：string
- Age：int
- Department：嵌套 Department 结构体
3. 在 main 函数中
创建一个员工：
- ID：1
- Name：张三
- Age：25
- 部门 ID：100
- 部门名称：研发部
然后打印这个员工的完整信息。