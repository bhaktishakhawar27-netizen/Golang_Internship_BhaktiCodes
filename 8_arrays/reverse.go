// Reversing an Array
package main

import "fmt"

func main() {
	var num [6]int = [6]int{10, 20, 30, 40, 50, 60}
	var temp, j int
	for i := 0; i < len(num)/2; i++ {
		j = len(num) - 1 - i
		temp = num[i]
		num[i] = num[j]
		num[j] = temp

	}

	fmt.Println(num)

}
