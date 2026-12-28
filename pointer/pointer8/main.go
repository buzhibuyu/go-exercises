package main

import "fmt"

func modifyA(p []int) {
	p = append(p, 100)
}

func modifyB(p *[]int) {
	*p = append(*p, 200)
}

func main() {

	nums := make([]int, 3, 5)
	nums[0] = 10
	nums[1] = 20
	nums[2] = 30
	modifyA(nums)

	fmt.Println(nums)
	fmt.Println(len(nums), cap(nums))
	modifyB(&nums)
	fmt.Println(nums)
	fmt.Println(len(nums), cap(nums))
}
