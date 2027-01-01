package main

import (
	"errors"
	"fmt"
)

type AppError struct {
	Code    int
	Message string
}

var ErrUserNotFound = errors.New("用户不存在")

func (a *AppError) Error() string {
	return a.Message
}

func getUser(id int) error {
	if id == 0 {
		return fmt.Errorf("get user failed: %w", ErrUserNotFound)
	} else if id == 1 {
		return fmt.Errorf(
			"register failed: %w",
			&AppError{
				Code:    5001,
				Message: "database error",
			},
		)
	} else {
		return nil
	}
}

func main() {

	err := getUser(0)
	if errors.Is(err, ErrUserNotFound) {
		fmt.Println(ErrUserNotFound)
	}

	err = getUser(1)
	var app *AppError

	if errors.As(err, &app) {
		fmt.Println(app.Code)
		fmt.Println(app.Message)
	}
}
