// Find the Sum of Each Row
package main

import "fmt"

func main() {
	var num [2][2]int = [2][2]int{{1, 2}, {3, 4}}
	var sum int
	for i := 0; i < 2; i++ {
		sum = 0
		for j := 0; j < 2; j++ {
			sum += num[i][j]
		}
		fmt.Println("Sum is", sum)
	}
}
