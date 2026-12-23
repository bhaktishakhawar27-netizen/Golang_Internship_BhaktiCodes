package main

import (
	"fmt"
)

func main() {
	var a [3][2]int
	var b [2][3]int
	var i, j int
	for i = 0; i < 3; i++ {
		for j = 0; j < 2; j++ {
			fmt.Scan(&a[i][j])
		}
	}
	fmt.Println("transpose matrix")
	for i = 0; i < 3; i++ {
		for j = 0; j < 2; j++ {
			b[j][i] = a[i][j]
		}
	}
	for i = 0; i < 2; i++ {

		for j = 0; j < 3; j++ {
			fmt.Print(b[i][j], " ")

		}
		fmt.Println(" ")
	}
}
