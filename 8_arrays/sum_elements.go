package main

import "fmt"

func main() {
	var num [5]int = [5]int{10, 20, 30, 40, 50}
	var sum int = 0
	for i := range num {
		sum += num[i]

	}
	fmt.Println(sum)
}
