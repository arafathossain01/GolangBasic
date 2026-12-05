package main

import "fmt"

func main() {
	// Anonymous function
	func(a int, b int) {
		z := a + b
		fmt.Println("Sum: ", z)
	}(10, 20)
}
