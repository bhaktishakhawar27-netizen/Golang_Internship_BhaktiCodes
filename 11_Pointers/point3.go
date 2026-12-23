// Write a Go program to print the address of a variable.
package main

import "fmt"

func main() {
	a := 20
	p := &a
	fmt.Println("p", p)
}
