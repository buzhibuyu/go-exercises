package main

import "fmt"

func modify(p *int) {
	*p = 200
}

func main() {
	a := 50
	modify(&a)
	fmt.Println(a)
}
