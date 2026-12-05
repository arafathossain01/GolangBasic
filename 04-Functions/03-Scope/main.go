package main

import "fmt"

var a = 10 // global variable
func show(a int) int { // top-level function
	d := 30      // local variable of show function
	sum := a + d // a is global so can access from any where
	return sum
}

func outer() {
	fmt.Println("This is outer function.")
	inner := func() { // local scope function
		fmt.Println("This is inner function, call from outer function.")
	}
	inner()
}
func main() { // top-level function
	b := 20 // local variable of main function
	sum := show(a)

	mul := a * b

	fmt.Println("Summation: ", sum)
	fmt.Println("Multiplication: ", mul)
	outer()
}
