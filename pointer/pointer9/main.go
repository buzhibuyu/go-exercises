package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func modify(u *User) {
	u.Name = "王五"
	u.Age = 30
}

func main() {
	user := User{
		Name: "张三",
		Age:  25,
	}

	modify(&user)
	fmt.Println(user)
}