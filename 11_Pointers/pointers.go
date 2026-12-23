package main

import "fmt"

func main() {
	a := 10
	var p *int
	p = &a

	fmt.Println("a", a)
	fmt.Println("p", p)
	fmt.Println("&a", &a)
	fmt.Println("*p", *p)

}
