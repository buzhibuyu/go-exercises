package main

import "fmt"

type Employee struct {
	ID   int
	Name string
	Age  int
	Department
}
type Department struct {
	ID   int
	Name string
}

func (e Employee) GetName() string{
	return e.Name
}
func (e *Employee) UpdateAge(age int) {
    // 修改员工年龄
	e.Age = age

}
type EmployeeInfo interface {
    GetName() string
    UpdateAge(age int)
}

func main() {

    employees := make(map[int]Employee)


	employees[1] = Employee{
		Name: "张三",
		Age:  20,
		ID :1,
		Department: Department{
			ID:1,
			Name:"研发部",
		},
	}


	emp, ok := employees[1]
	if !ok {
		fmt.Println("员工不存在")
		return
	}
	var info EmployeeInfo = &emp



    // 第六步：取出员工，调用 Get 方法
	info.UpdateAge(25)
	employees[1] = emp
	info.GetName()
	fmt.Println(emp)
	fmt.Println(employees)


}