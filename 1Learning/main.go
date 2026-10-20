package main // every go program is a part of package. main is a package.

import (
	"custom.com/mathlib" // import custom package.
	"fmt"                //import the fmt from the main package.
)

func main() {

	/*---------if else & switch case----------*/
	ifelse()
	SwitchCase()

	/*------- Package Scope -------*/
	num := 10
	num2 := 20
	fmt.Println("----------Custom Pckage----------")
	mathlib.Add(num, num2)
}
