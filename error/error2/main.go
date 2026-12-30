package main

import "fmt"

func getUser(id int) (string, error) {
	if id == 1 {
		return "张三", nil
	} else if id == 2 {
		return "李四", nil
	} else {
		return "", fmt.Errorf("用户 %d 不存在", id)
	}

}

func main() {

	for _, id := range []int{1, 2, 3} {
		name, err := getUser(id)

		if err != nil {
			fmt.Println(err)
			continue
		}

		fmt.Println(name)
	}

}
