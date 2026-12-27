package main

import "fmt"

func main() {
    m := make(map[string]int)

    m["Go"] = 100
    m["Java"] = 200
    m["Python"] = 300

    fmt.Println(len(m))

    fmt.Println(m["Go"])

    fmt.Println(m["PHP"])

    value, ok := m["PHP"]
    fmt.Println(value, ok)

    delete(m, "Java")

    fmt.Println(len(m))
}