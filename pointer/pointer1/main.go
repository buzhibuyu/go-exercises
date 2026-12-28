package main

import "fmt"

func main() {
	var a = 10
	p := &a
	*p = 100

	fmt.Println(a)
	fmt.Println(p)
	fmt.Println(*p)
	fmt.Println(p==nil)
}
