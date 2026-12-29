package main

import "fmt"

type Address struct {
	City string
}

type User struct {
	Name    string
	Address Address
	scores  []int
}

func modifyUser(u *User) {
	u.Address.City = "南京"
	u.Name = "李四"
	u.scores[0] = 99
	u.scores = append(u.scores, 110)
}

func main() {
	var user User
	user = User{
		Name: "张三",
		Address: Address{
			City: "武汉",
		},
		scores: []int{10, 20, 30},
	}

	modifyUser(&user)

	fmt.Println(user)

}
