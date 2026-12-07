<p align="center" style="font-size:30px"><b>Chapter-03</b></p>

---

<p align="center" style="font-size:28px">GO Function</p>

Function মানে হলো এমন একটি কোড ব্লক, যেটা নির্দিষ্ট একটা কাজ করার জন্য তৈরি করা হয় এবং প্রয়োজন হলে বারবার ব্যবহার করা যায়।

**Function কেন ব্যবহার করা হয়?**
- একই কাজ বারবার লিখতে হয় না
- কোড ছোট ও পরিষ্কার থাকে
- Debug করা সহজ হয়
- Reusable (পুনরায় ব্যবহারযোগ্য)

Function তখনই কাজ করে যখন তাকে **invoked** করা হয়।

**Function Types**

1. **Standard Function or Named Function**

   - একটা normal function যার নাম থাকবে এবং সহজেই call করা যাবে। 
  
```go
package main

import "fmt"

// standerd function
func add() {
	num1 := 20
	num2 := 30

	sum := num1 + num2

	fmt.Println("Sum =",sum)
}
func main() {
	add() // invoked 
}
```

<div>
<img src="./images/standard_function.png">
<p align="center"><em>Standard Function</em></p>
</div>

প্রথমে compile time এ code segment এ add ও main function জায়গা করে নিবে। এই code এ কোনো global variable নেই, তাই data segment খালি থাকবে। পরে code execution শুরু হলে আগে main function চলবে, আর stack এ main এর জন্য একটা stack frame তৈরি হবে। main এর ভিতরে add() call হওয়ায় stack এ main frame এর পরে add এর জন্য আলাদা একটা নতুন stack frame তৈরি হবে, আর এটাও stack এর শেষ থেকে একবারে তৈরি হয়। add এর local variable num1, num2 আর sum তার নিজের frame এর ভিতরেই থাকবে। add এর কাজ শেষ হলে stack সাথে সাথে তাকে pop করে দিবে, ফলে num1, num2 ও sum সব stack থেকে গায়েব হয়ে যাবে। তারপর main এর কাজও শেষ হলে সেটাও pop হয়ে যাবে আর stack পুরো খালি হয়ে program শেষ হবে। পুরো সময়ে কোনো variable বাইরে escape না করায় heap এর কোনো ব্যবহার হবে না।

2. **Returned Function**
   
   - যখন function কোনো কিছু return করবে তখন তাকে Returned Function বলে।
  
   **Parameter** = function এর ভিতরের variable (placeholder)

   **Argument** = function call করার সময় যে actual value পাঠানো হয়

```go
package main

import "fmt"

func add(num1 int, num2 int) int {
	sum := num1 + num2
	return sum
}

func main() {
	result := add(10, 20)

	fmt.Println("Sum =", result)
}
```

<div>
<img src="./images/returned_function.png">
<p align="center"><em>Returned Function</em></p>
</div>

প্রথমে compile time এ code segment এ add ও main function জায়গা করে নিবে। এই code এ কোনো global variable নেই, তাই data segment খালি থাকবে। পরে code execution শুরু হলে আগে main function চলবে, আর stack এ main এর জন্য একটা stack frame তৈরি হবে। main এর ভিতরে result নামে একটা local variable আছে, তাই সেটা main এর নিজের frame এর ভিতরেই জায়গা নিবে, যদিও শুরুতে তার কোনো মান থাকবে না। এরপর add(10, 20) call হওয়ায় stack এ main frame এর পরে add এর জন্য আলাদা একটা নতুন stack frame তৈরি হবে, আর এটাও stack এর শেষ থেকে একবারে তৈরি হয়। 10 আর 20 মান দুটো add এর parameter num1 আর num2 এ copy হয়ে তার frame এ চলে আসবে, আর sum := num1 + num2 চলার পর sum এর মান হবে 30, যেটাও add এর নিজের frame এই থাকবে। return sum এ add এই 30 মানটা ফেরত পাঠাবে, আর সেই মান main এর result variable এ গিয়ে বসবে। মান ফেরত দেওয়ার পর add এর কাজ শেষ হওয়ায় stack সাথে সাথে তাকে pop করে দিবে, ফলে num1, num2 ও sum সব stack থেকে গায়েব হয়ে যাবে, কিন্তু 30 মানটা result এর ভিতরে main frame এ থেকে যাবে। এরপর fmt.Println("Sum =", result) চলার সময় result সে নিজের ভিতরেই পেয়ে যাবে, শেষে main এর কাজও শেষ হলে সেটাও pop হয়ে যাবে আর stack পুরো খালি হয়ে program শেষ হবে। পুরো সময়ে কোনো variable বাইরে escape না করায় heap এর কোনো ব্যবহার হবে না।

3. **Init function**
   
   - init func() এর কোন input নাই আর এটা কোন কিছু return ও করে নাহ। program শুরু হওয়ার আগে init func() call হবে পরে main func() কল হবে। এই function কে আমরা call করতে পারবো নাহ, কম্পিউটার নিজে নিজে এটাকে call করে।

---

<p align="center" style="font-size:28px">Scope</p>

কোনো variable বা function-কে program-এর কোন কোন জায়গা থেকে access করা যাবে, সেই সীমারেখাই তার **scope**।

Go-তে একটি function-এর local variable সাধারণত শুধু সেই function-এর ভিতরেই access করা যায়। কিন্তু package-level variable/function package-এর উপযুক্ত scope থেকে access করা যায়। তাই `main()` নিজের local variable এবং package-level variable access করতে পারে, কিন্তু অন্য কোনো function-এর local variable সরাসরি access করতে পারে না।

<h3>Scope ৩ প্রকার</h3>

**১. Global Scope**

- Go এর package এর সব জায়গা থেকে access করা যাবে।
- function এর **বাইরে** declare করা হয়।
- Top-level function গুলো global scope এ add হবে।

```go
package main

import "fmt"

var a = 10 // global variable
func show(a int) int { // top-level function
	d := 30      // local variable of show function
	sum := a + d // a is global so can access from any where
	return sum
}

func main() { // top-level function
	b := 20 // local variable of main function
	sum := show(a)

	mul := a * b

	fmt.Println("Summation: ", sum)
	fmt.Println("Multiplication: ", mul)
}
```

<div>
<img src="./images/scope1.png">
</div>

> **নোট:** Go তে global মানে আসলে **package-level**। নামের প্রথম অক্ষর ছোট হাতের (`message`) হলে শুধু ওই package এর ভিতরে পাওয়া যায়। বড় হাতের (`Message`) হলে অন্য package থেকেও access করা যায়।

---

**২. Local Scope**

- শুধু function এর ভিতরে কাজ করবে।
- function এর ভিতরে declare করা হয়।
- একটা function এর ভিতর অন্য একটা function থাকলে ওইটা local scope এ থাকবে।

```go
func outer(){ // global scope function
	inner:= func(){ // local scope function

	}
}
func main() {
	age := 25 // local variable
	fmt.Println(age) // কাজ করবে

	inner() // Error: undefined: inner
}

func other() {
	fmt.Println(age) // Error: age undefined
}
```

---

**৩. Block Scope**

- `{}` এর ভিতরের অংশকে block বলে।
- block এর ভিতরে variable declare করলে variable শুধু ওই block এর ভিতরেই কাজ করবে, বাইরে কাজ করবে না।

Block scope তৈরি হয় যেসব জায়গায়:

1. `if`
2. `for`
3. `switch`
4. function

**if এর block**

```go
if num := 10; num > 5 {
	fmt.Println(num) // কাজ করবে
}

fmt.Println(num) // Error: num undefined
```

**for এর block**

```go
for i := 0; i < 3; i++ {
	fmt.Println(i) // কাজ করবে
}

fmt.Println(i) // Error: i undefined
```

**switch এর block**

```go
switch day := 2; day {
case 1:
	fmt.Println("Saturday")
case 2:
	fmt.Println("Sunday")
}

fmt.Println(day) // Error: day undefined
```

**function এর block**

```go
func greet() {
	name := "Rahim" // শুধু greet() এর ভিতরে
	fmt.Println(name)
}
```

---

**Variable Shadowing**

ভিতরের scope এ বাইরের variable এর নামেই নতুন variable declare করলে ভিতরের scope এ নতুনটি ব্যবহৃত হয়। বাইরের variable এর মান বদলায় না। একে **shadowing** বলে।

```go
package main

import "fmt"

var x = 10 // global

func main() {
	x := 20 // local, global x কে shadow করছে
	fmt.Println(x) // 20
}

// main এর বাইরে global x এর মান এখনও 10
```

---

<p align="center" style="font-size:28px">Package এর নাড়ীভুঁড়ি </p>

Package scope হচ্ছে একই package এর ভিতরে সব file থেকে সব জিনিস (function, variable) সরাসরি দেখা ও ব্যবহার করতে পারা, এর জন্য import লাগে না। Package মানে সাধারণত একটা folder। একই folder এ একাধিক file থাকলে **সবগুলোর package এর নাম একই দিতে হয়**। একাধিক file একসাথে run করতে হলে go run file1.go file2.go file3.go লিখতে হয়। 

```go
package main

var (
	a = 10
	b = 20
)

func main() {
	p := 40
	q := 50

	add(p, q)
}
```
```go
package main

import "fmt"

func add(x int, y int) {
	z := x + y
	fmt.Println("Sum is: ", z)
}
```
<div>
<img src="./images/package1.png">
<p align="center"><em>One package two file</em></p>
</div>

Go তে নিজের লেখা এক package থেকে অন্য package এর code ব্যবহার করতে হলে প্রথমে `go mod init module_name` দিয়ে একটি module তৈরি করতে হয়, যা project এর dependency management সহজ করে। যে file এ অন্য package এর জিনিস দরকার, সেখানে module_name/package_folder path দিয়ে সেই package import করতে হয়, তারপর package_name.Identifier আকারে function, variable বা struct ব্যবহার করা যায়। তবে শুধু capital letter দিয়ে শুরু হওয়া identifier গুলোই exported (public) হয়ে অন্য package থেকে access করা যায়। Small letter দিয়ে শুরু হলে তা private থাকে এবং শুধু ওই package এর ভিতরেই ব্যবহার করা যায়। main package হলো program এর entry point, যেখান থেকে অন্য package এর function import করে ব্যবহার করা হয়।

---

5. **Anonymous Function or IIFE (Immediately Invoked Function Expression)**
   - যে function এর নাম নাই তাই anonymous function. **Anonymous function কে কোনো না কোনো function এর ভিতরে রাখতে হবে অথবা variable এ assign করতে হবে।** Anonymous function runtime এ তৈরি হয়, memory তে temporary থাকে। কোন function কে যদি define করার সাথে সাথে invoked করা হয় তাহলে সেইটা immediately invoked function expression.

```go
package main

import "fmt"

func main() {
	// Anonymous function
	func(a int, b int) {
		z := a + b
		fmt.Println("Sum: ", z)
	}(10, 20)
}

```

<div>
<img src="./images/anon_function.png">
<p align="center"><em>Anonymous Function</em></p>
</div>

> Anonymous function এর body ও code segment এই থাকে (compiler ভিতরে তাকে main.func1 ধরনের একটা নাম দেয়)। Call হলে সেটা একটা সাধারণ function এর মতোই নিজের stack frame পায়, আর শেষ হলে pop হয়।

6. **Function Expression or Assign Function in variable**
   - একটা function কে যদি variable-এ assign করা হয়, তাহলে সেটাকে function expression বলা হয়. Function expression এ local scope এ expression এর আগে function invoked করে ফেললে আর কাজ করবে নাহ।

<div>
<img src="./images/function_expression.png">
<p align="center"><em></em></p>
</div>

> add একটা সাধারণ local variable, তাই সে main এর frame এ জায়গা নেয়, কিন্তু function এর body সেখানে থাকে না। Body থাকে code segment এ, আর add শুধু তার reference ধরে রাখে।

**Function expression `(add := func(...) {...})` আসলে একটা সাধারণ local variable declaration। Go তে function এর ভিতরের কোনো variable তার declaration এর লাইন থেকে scope এ আসে, তার আগের লাইনে সেটা কেউ চেনে না। তাই declare করার আগে add(20, 30) লিখলে compiler undefined: add error দেয়। এই error আসে compile time এ, runtime এ না। তাই program চালুই হয় না, stack frame বা memory র কোনো ধাপ পর্যন্ত যাওয়া হয় না।**

7. **First Order Function**
   - যে ফাংশন শুধু সাধারণ মান (value) ইনপুট হিসেবে নেয় এবং সাধারণ মানই ফেরত দেয়। অন্য কোনো ফাংশনকে ইনপুট হিসেবে নেয় না, ফাংশন ফেরতও দেয় না।
     1. Standard function or name function
     2. anonymous function
	 3. IIFE
	 4. function expression

8. **Higher Order Function or First Class Function**
   - Higher order function ৩ টা জিনিস follow করেঃ
     - Parameter হিসাবে function কে receive করবে
     - Function return করবে
     - both

```go
package main

import "fmt"

func processOperation(a int, b int, op func(x int, y int)) {
    op(a, b)
}

func add(x int, y int) {
    sum := x + y
    fmt.Println("Sum is:", sum)
}
func main() {
    processOperation(10, 20, add)
}
```
<div>
<img src="./images/higherorder.png">
<p align="center"><em>Higher Order Function</em></p>
</div>

- **Compile time:** add, main, processOperation এর instruction code segment এ জায়গা নিয়েছে, Data segment খালি, কারণ কোনো global variable নেই।
- **Execution শুরু:** main এর stack frame তৈরি হলো। main এর নিজের কোনো local variable নেই। 
- **processOperation(10, 20, add) call:** main frame এর পরে নতুন frame তৈরি হলো। 10 আর 20 copy হয়ে a ও b তে এলো। add এখানে () ছাড়া লেখা, তাই সে call হয়নি, শুধু code segment এর add এর reference op তে রাখা হলো।
- op(a, b) চলায় op এর reference ধরে code segment এর add চললো, আর processOperation frame এর পরে add এর নতুন frame তৈরি হলো। a, b এর মান copy হয়ে x = 10, y = 20 হলো। sum := x + y চলে sum = 30 হলো। x, y, sum সবই add এর নিজের frame এ আছে।
- add এর কাজ শেষ, তাই add frame pop হবে । x, y, sum গায়েব হবে। processOperation এর আর কোনো কাজ বাকি নেই, তাই তার frame ও pop হবে। a, b, op গায়েব। main এর কাজও শেষ, main frame pop হলো। Stack পুরো খালি, program শেষ। কোনো variable escape করেনি, তাই heap এর দরকার হয়নি।

9. **Callback Function**
   - Higher Order Function এর ভিতরে parameter হিসেবে যে function পাঠানো হয়, সেটাকেই সাধারণভাবে Callback Function বলে।

10. **First Class Citizen**
    - যাদের variable এ assigen করা যায়, function এর argument হিসাবে পাঠানো যায়, function থেকে return করা যায় তাদের first class citizen বলে। যেহেতু go তে function কে ও return করতে পারি, variable এ assigen করতে পারি তাই higher order funtion কে first class function বলা হয়।