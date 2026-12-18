package main

import "fmt"

//const age=90

func main() {

	//:= cant be declared outsiide
	//const name ="golang"
	//name="javascript"
	//const age=70

	//fmt.Println(age)

	const (
		port = 5000
		host = "localhost"
	)

	fmt.Println(port, host)

}
