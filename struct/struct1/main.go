package main

import "fmt"

type Emplyee struct {
	Name       string
	Age        int
	Salary     float64
	Department string
	Active     bool
}

func main() {
	user1 := Emplyee{
		Name:       "张三",
		Age:        18,
		Salary:     3000,
		Department: "技术部",
		Active:     true,
	}
	var user2 Emplyee
	user2.Name = "李四"
	user2.Age = 20
	user2.Salary = 6000
	user2.Department = "行政部"
	user2.Active = true

	var user3 Emplyee

	fmt.Println(user1)
	fmt.Println(user2)
	fmt.Println(user3)

}
