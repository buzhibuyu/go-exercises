package main

import "fmt"

func modify(p *[3]int){
	p[0] = 999
}

func main() {
	nums := [3]int{10, 20, 30}
	modify(&nums)
	fmt.Println(nums)
}
