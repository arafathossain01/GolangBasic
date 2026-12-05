package main

import "fmt"

func main() {

	add := func(a int, b int) {
		z := a + b
		fmt.Println("Sum is:", z)
	}
	add(20, 30)
}
