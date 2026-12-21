// average of array elements
package main

import "fmt"

func main() {
	var num [5]int = [5]int{10, 20, 30, 40, 50}
	sum := 0
	avg := 0
	for i := 0; i < len(num); i++ {
		sum += num[i]
		avg = (sum) / (len(num))
	}
	fmt.Println("Sum is", sum)
	fmt.Println("Average is", avg)
}
