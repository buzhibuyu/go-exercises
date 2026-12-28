package main
import "fmt"

func modify(p []int){
	p[0] = 100
}

func main() {
	nums := []int{10, 20, 30}


	fmt.Println(nums)
	modify(nums)
	fmt.Println(nums)
}
