package main

import (
	"errors"
	"fmt"
)

var ErrInvalidAge = errors.New("年龄不合法")


func checkAge(age int)error{
	if age <0{
		return fmt.Errorf("年龄校验失败：%w", ErrInvalidAge)
	}
	return nil
}

func main() {
	err:=checkAge(-1)
	fmt.Println(err)
	fmt.Println(errors.Is(err,ErrInvalidAge))

	err=checkAge(20)
	fmt.Println(err)
	fmt.Println(errors.Is(err,ErrInvalidAge))

}