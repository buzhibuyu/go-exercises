package main

import (
	"errors"
	"fmt"
)

type AppError struct {
	Code    int
	Message string
}

func (a *AppError) Error() string {

	return a.Message
}

func main() {
	a := &AppError{
		Code:    4001,
		Message: "用户不存在",
	}

	err := fmt.Errorf("查询用户失败 %w", a)
	var target *AppError
	if errors.As(err, &target) {
		fmt.Println(target.Code)
		fmt.Println(target.Message)
	}

}
