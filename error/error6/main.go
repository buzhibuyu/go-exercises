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

	a1 := &AppError{
		Code:    4001,
		Message: "用户不存在",
	}

	err := fmt.Errorf("用户错误 %w", a1)

	if errors.Is(err, errors.New("用户不存在")) {

	}
	a2 := &AppError{
		Code:    4002,
		Message: "密码错误",
	}
	err1 := fmt.Errorf("用户错误 %w", a2)
	var app *AppError
	if errors.As(err1, &app) {
		fmt.Println(app.Code)
		fmt.Println(app.Message)

	}

}
