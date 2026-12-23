// Matrix Multiplication
package main

import "fmt"

func main() {
	var a [2][2]int
	var b [2][2]int
	var c [2][2]int
	var i, j int
	fmt.Println("ENTER FIRST ARRAY")
	for i = 0; i < 2; i++ {
		for j = 0; j < 2; j++ {
			fmt.Scan(&a[i][j])
		}
	}
	fmt.Println("ENTER SECOND ARRAY")
	for i = 0; i < 2; i++ {
		for j = 0; j < 2; j++ {
			fmt.Scan(&b[i][j])
		}
	}
	fmt.Println("MATRIX MULTIPLICATION")
	for i = 0; i < 2; i++ {
		for j = 0; j < 2; j++ {
			for k := 0; k < 2; k++ {
				c[i][j] += a[i][j] * b[i][j]
			}
		}
	}
	for i = 0; i < 2; i++ {
		for j = 0; j < 2; j++ {
			fmt.Println(a[i][j])
		}
	}
	for i = 0; i < 2; i++ {
		for j = 0; j < 2; j++ {
			fmt.Println(b[i][j])
		}
	}
	fmt.Println("MATRIX MULTIPLICATION ANSWER")
	for i = 0; i < 2; i++ {
		fmt.Println(" ")
		for j = 0; j < 2; j++ {
			fmt.Print(c[i][j], "  ")
		}
		fmt.Println(" ")
	}
}
