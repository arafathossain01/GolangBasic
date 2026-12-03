package main
import (
	"fmt"
	"math"
	"unsafe"
)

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

func main() {
	// int: platform dependent (64 bit on most modern machines)
	var a int = 42
	fmt.Println(a) // 42

	// int8: -128 to 127
	var b int8 = 127
	fmt.Println(b) // 127
	b++            // overflow wraps around
	fmt.Println(b) // -128

	// int16: -32,768 to 32,767
	var c int16 = -32768
	fmt.Println(c) // -32768

	// int32: about -2.1 billion to 2.1 billion
	var d int32 = 2147483647
	fmt.Println(d) // 2147483647

	// int64: very large range
	var e int64 = 9223372036854775807
	fmt.Println(e) // 9223372036854775807

	// uint: platform dependent, no negatives
	var f uint = 100
	fmt.Println(f) // 100

	// uint8: 0 to 255
	var g uint8 = 255
	fmt.Println(g) // 255
	g++            // wraps around to 0
	fmt.Println(g) // 0

	// uint16: 0 to 65,535
	var h uint16 = 65535
	fmt.Println(h) // 65535

	// uint32: 0 to about 4.29 billion
	var i uint32 = 4294967295
	fmt.Println(i) // 4294967295

	// uint64: 0 to about 18.4 quintillion
	var j uint64 = 18446744073709551615
	fmt.Println(j) // 18446744073709551615

	// check the type and size of each
	fmt.Printf("%T %T %T\n", a, b, j) // int int8 uint64
	fmt.Println(math.MaxInt8, math.MinInt8) // 127 -128

	// byte (alias for uint8): raw data
	var by byte = 'A'
	fmt.Println(by)        // 65
	fmt.Printf("%c\n", by) // A

	data := []byte("Go")
	fmt.Println(data) // [71 111]

	// rune (alias for int32): a Unicode character
	var r rune = '世'
	fmt.Println(r)        // 19990
	fmt.Printf("%c\n", r) // 世

	text := "héllo"
	fmt.Println(len(text))         // 6 (bytes, because é takes 2 bytes)
	fmt.Println(len([]rune(text))) // 5 (characters)

	// uintptr: an integer big enough to hold a memory address
	x := 42
	addr := uintptr(unsafe.Pointer(&x))
	fmt.Println(addr) // some memory address, e.g. 824634445848

	folating()
}