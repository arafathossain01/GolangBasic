package main
import "fmt"

func folating(){
	// float32 and float64
	var f1 float32 = 3.14159265358979
	var f2 float64 = 3.14159265358979
	fmt.Println(f1) // 3.1415927 (precision is lost)
	fmt.Println(f2) // 3.14159265358979

	pi := 3.14 // type inferred as float64
	fmt.Printf("%T\n", pi) // float64

	// complex64 and complex128
	var c1 complex64 = complex(2, 3)
	var c2 complex128 = 4 + 5i
	fmt.Println(c1)                   // (2+3i)
	fmt.Println(c2)                   // (4+5i)
	fmt.Println(real(c2), imag(c2))   // 4 5
	fmt.Println(c1 * c1)              // (-5+12i)

	// bool
	var isOn bool = true
	var isDone bool // zero value is false
	fmt.Println(isOn, isDone)         // true false
	fmt.Println(isOn && !isDone)      // true
	fmt.Println(5 > 3)                // true

	// string
	var name string = "Golang"
	greeting := "Hello, " + name
	fmt.Println(greeting)             // Hello, Golang
	fmt.Println(len(name))            // 6
	fmt.Println(name[0])              // 71 (a byte, not a character)
	fmt.Println(name[0:2])            // Go
	fmt.Println(`raw string \n stays as is`)
}