package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func modifyUser(u *User) {
	u.Name = "王五"
	u.Age = 30
}
func modifySlice(s *[]int) {
	*s = append(*s, 100)
}

func main() {
	user := User{}

	modifyUser(&user)
	slice := []int{10, 20, 30}
	modifySlice(&slice)

	fmt.Println(user)
	fmt.Println(slice)

}