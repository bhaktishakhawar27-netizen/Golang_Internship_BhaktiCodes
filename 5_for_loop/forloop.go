package main

import "fmt"

// for  ->only construct in go for looping
func main() {
	//while loop
	i := 1
	for i <= 3 {
		fmt.Println(i)
		i++
		//i=i+1
	}

	//infinite loop
	// for{
	println("bdcjsbdgfbae")
	//}

	//classic for loop
	for i := 0; i <= 3; i++ {
		//break
		if i == 2 {
			continue
		}

		fmt.Println(i)
	}

	fmt.Println("bhaktiii")

	//1.22ver range
	for i := range 33 {
		fmt.Println(i)
	}

}
