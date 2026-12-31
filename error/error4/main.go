package main

import (
	"errors"
	"fmt"
)

type AppError struct {
	Code    int
	Message string
}

func (e *AppError) Error() string {
	return  e.Message

}

func main() {
	originalErr  := &AppError{
		Code:    4001,
		Message: "用户不存在",
	}
	// 第一步：包装原始错误
err := fmt.Errorf("查询用户失败：%w", originalErr)

// 第二步：准备接收错误对象的变量
var target *AppError

// 第三步：提取错误对象
if errors.As(err, &target) {
    fmt.Println(target.Code)
    fmt.Println(target.Message)
}

}
