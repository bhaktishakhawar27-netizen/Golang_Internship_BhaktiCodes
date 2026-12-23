// Sum and Average of Slice Elements
package main

import "fmt"

func main() {
	num := []int{10, 20, 30, 40, 50}
	var avg, sum int
	for i := 0; i < len(num); i++ {
		sum += num[i]
	}
	fmt.Println("Sum is ", sum)
	avg = sum / len(num)
	fmt.Println("average is:", avg)

}
