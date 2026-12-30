package main

import (
	"fmt"
)

func getUser(id int) (string,error) {
	if id != 1 {
		return "", fmt.Errorf("用户 %d 不存在",id)
	}
	return "张三",nil
}

func main() {
	name,err :=getUser(2)
	if err!=nil{
		fmt.Println(err)
		return
	}
	fmt.Println(name)

}