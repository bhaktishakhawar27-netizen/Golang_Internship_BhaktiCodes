// Finding Maximum and Minimum in Slice
package main

import "fmt"

func main() {
	num := []int{10, 20, 80, 60, 999}
	var max int = num[0]
	for i := 0; i < len(num); i++ {
		if max < num[i] {
			max = num[i]
		}
	}
	fmt.Println("Maximum number in slice:", max)
}
