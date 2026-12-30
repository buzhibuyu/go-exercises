package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func (u User) GetName() string {
	return u.Name
}

func (u *User) SetAge(age int) {
	u.Age = age
}

type UserInfo interface {
	GetName() string
}

func main() {

	var u User
	u.Name = "张三"
	u.Age = 18

	u.SetAge(20)
	var info UserInfo = &u
	fmt.Println(info.GetName())

	fmt.Println(u.Age)

}
