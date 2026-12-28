package main

import "fmt"

func modify(p *int) {
	*p = *p * 2
}

func main() {
	a := 15
	p := &a
	modify(p)
	fmt.Println(a)
}
