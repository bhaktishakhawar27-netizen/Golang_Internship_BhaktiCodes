package main

import "fmt"

func main() {
	var a [2][2]int = [2][2]int{{1, 2}, {3, 4}}
	var b [2][2]int = [2][2]int{{10, 20}, {30, 40}}
	var result [2][2]int
	var i, j, sum int
	fmt.Println("A", a)
	fmt.Println("B", b)

	for i = 0; i < 2; i++ {
		for j = 0; j < 2; j++ {
			result[i][j] = a[i][j] + b[i][j]
		}
	}

	for i = 0; i < 2; i++ {
		for j = 0; j < 2; j++ {
			fmt.Println(a[i][j], "+", b[i][j], "=", result[i][j])
		}
	}

	fmt.Println("Sum of all matrices")
	for i = 0; i < 2; i++ {
		for j = 0; j < 2; j++ {
			sum += a[i][j] + b[i][j]
		}
	}
	fmt.Println(sum)
}
