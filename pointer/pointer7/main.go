package main

import "fmt"


func modifyValue(p [3]int){
	p[0] = 100
}

func modifyPointer(p *[3]int){
	p[1] = 200
}

func main() {
	nums := [3]int{10, 20, 30}

	modifyValue(nums)
	fmt.Println(nums)

	modifyPointer(&nums)
	fmt.Println(nums)

}