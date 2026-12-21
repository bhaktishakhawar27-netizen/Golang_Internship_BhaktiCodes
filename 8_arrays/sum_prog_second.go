package main

import "fmt"

func main() {
	//var num [5]int = [5]int{5, 10, 15, 20, 25}
	num := [5]int{5, 10, 15, 20, 25}
	var sum int = 0
	for i := 0; i < len(num); i++ {
		sum += num[i]
	}
	fmt.Println("sum is", sum)
}
