package main 

import (
	"custom.com/mathlib" // import custom package.
	"fmt"                
)

func main() {
	/*------- Package Scope -------*/
	num := 10
	num2 := 20
	fmt.Println("----------Custom Pckage----------")
	mathlib.Add(num, num2)
}
