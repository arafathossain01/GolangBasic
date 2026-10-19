package main // every go program is a part of package. main is a package.

import (
	"custom.com/mathlib" // import custom package.
	"fmt"                //import the fmt from the main package.
)

func main() {

	/*---------if else & switch case----------*/
	// ifelse()
	// SwitchCase()

	/*------- Package Scope -------*/
	num := 10
	num2 := 20
	fmt.Println("----------Custom Pckage----------")
	mathlib.Add(num, num2)

	/*---------Function----------*/
	fmt.Println("----------Function----------")
	// standard function
	add(30, 45)

	// returnd function
	sum := add2(30, 20)
	fmt.Println("Sum (Returned function):", sum)
	addition, multiplication := getNumbers(5, 6)
	fmt.Println(addition, multiplication)

	//anonymous function or IIFE function
	func(x int, y int) {
		z := x + y
		fmt.Println("Anonymous function: ", z)
	}(10, 20)

	// function expression
	mul(10, 20)

	// higher order function
	operation(10, 20, add1)
	op := operation1()
	op(5, 7)

}

// a normal function
func add1(x int, y int) {
	z := x + y
	fmt.Println(z)
}
