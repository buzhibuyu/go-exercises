package main

import "fmt"

// func main() {
// 	// var a = make([]int, 3, 5)
// 	// a[0] = 10
// 	// a[1] = 20
// 	// a[2] = 30
// 	// fmt.Println(len(a), cap(a))

// 	// a = append(a, 40)
// 	// a = append(a, 50)

// 	// a[0] = 100

// 	// a = append(a[:1], a[2:]...)

// 	// for i, v := range a {
// 	// 	fmt.Println(i, v)
// 	// }

// 	// fmt.Println(len(a), cap(a))

// 	// a := make([]int, 2, 4)
// 	// a[0] = 10
// 	// a[1] = 20

// 	// b := append(a, 30)
// 	// c := append(a, 40)

// 	// b[0] = 100
// 	// c[1] = 200

// 	// fmt.Println(a)
// 	// fmt.Println(b)
// 	// fmt.Println(c)

// 	// a := make([]int, 2, 3)

// 	// b := append(a, 30)
// 	// c := append(b, 40)
// 	// d := append(c, 50)

// 	// d[0] = 999

// 	// a[0] = 888
// 	// c[1] = 777
// 	// fmt.Println(a)
// 	// fmt.Println(b)
// 	// fmt.Println(c)
// 	// fmt.Println(d)


// 	var a = make([]int,3,5)
// 	a[0] = 10
// 	a[1] = 20
// 	a[2] = 30
// 	fmt.Println(len(a),cap(a))

// 	a = append(a,40)
// 	a = append(a,50)
// 	fmt.Println(len(a),cap(a))

// 	a[0] = 100
// 	fmt.Println(a)

// 	a = append(a[:1],a[2:]...)
// 	fmt.Println(a)

// 	for i,v := range a{
// 		fmt.Println(i,v)
// 	}

// 	fmt.Println(len(a),cap(a))
// }

func change(s []int) {
    s = append(s, 4)
    s[0] = 100
}

func main() {
    nums := make([]int, 3, 3)
    nums[0] = 1
    nums[1] = 2
    nums[2] = 3

    change(nums)

    fmt.Println(nums)
}