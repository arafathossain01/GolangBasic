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
  
2. **Returned Function**
   
   - যখন function কোনো কিছু return করবে তখন তাকে Returned Function বলে।
  
   **Parameter** = function এর ভিতরের variable (placeholder)

   **Argument** = function call করার সময় যে actual value পাঠানো হয়

```go
function add(int a, int b) {   //  a, b => parameters
    return a + b;
}
add(5, 3);  //  5, 3 => arguments
```

3. **Init function**
   
   - init func() এর কোন input নাই আর এটা কোন কিছু return ও করে নাহ। program শুরু হওয়ার আগে init func() call হবে পরে main func() কল হবে। এই function কে আমরা call করতে পারবো নাহ, কম্পিউটার নিজে নিজে এটাকে call করে।

---

<p align="center" style="font-size:28px">Scope</p>

কোনো variable বা function-কে program-এর কোন কোন জায়গা থেকে access করা যাবে, সেই সীমারেখাই তার **scope**।

Go-তে একটি function-এর local variable সাধারণত শুধু সেই function-এর ভিতরেই access করা যায়। কিন্তু package-level variable/function package-এর উপযুক্ত scope থেকে access করা যায়। তাই `main()` নিজের local variable এবং package-level variable access করতে পারে, কিন্তু অন্য কোনো function-এর local variable সরাসরি access করতে পারে না।

### Scope ৩ প্রকার

1. Global Scope
2. Local Scope
3. Block Scope

---

**১. Global Scope**

- Go এর package এর সব জায়গা থেকে access করা যাবে।
- function এর **বাইরে** declare করা হয়।
- Top-level function গুলো global scope এ add হবে।

```go
package main

import "fmt"

var message = "Hello" // global variable

func show() {
	fmt.Println(message) // এখানেও পাওয়া যাবে
}

func main() {
	fmt.Println(message) // এখানেও পাওয়া যাবে
	show()
}
```

> **নোট:** Go তে global মানে আসলে **package-level**। নামের প্রথম অক্ষর ছোট হাতের (`message`) হলে শুধু ওই package এর ভিতরে পাওয়া যায়। বড় হাতের (`Message`) হলে অন্য package থেকেও access করা যায়।

---

**২. Local Scope**

- শুধু function এর ভিতরে কাজ করবে।
- function এর ভিতরে declare করা হয়।
- একটা function এর ভিতর অন্য একটা function থাকলে ওইটা local scope এ থাকবে।

```go
func main() {
	age := 25 // local variable
	fmt.Println(age) // কাজ করবে
}

func other() {
	fmt.Println(age) // Error: age undefined
}
```

### Function এর ভিতরে function

Go তে function এর ভিতরে নাম ছাড়া (anonymous) function লিখে variable এ রাখা যায়। এটি শুধু ওই function এর ভিতরেই ব্যবহার করা যায়।

```go
func main() {
	sayHi := func() {
		fmt.Println("Hi")
	}

	sayHi() // কাজ করবে
}
// main এর বাইরে sayHi পাওয়া যাবে না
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

### if এর block

```go
if num := 10; num > 5 {
	fmt.Println(num) // কাজ করবে
}

fmt.Println(num) // Error: num undefined
```

### for এর block

```go
for i := 0; i < 3; i++ {
	fmt.Println(i) // কাজ করবে
}

fmt.Println(i) // Error: i undefined
```

### switch এর block

```go
switch day := 2; day {
case 1:
	fmt.Println("Saturday")
case 2:
	fmt.Println("Sunday")
}

fmt.Println(day) // Error: day undefined
```

### function এর block

```go
func greet() {
	name := "Rahim" // শুধু greet() এর ভিতরে
	fmt.Println(name)
}
```

---

## Variable Shadowing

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

## সংক্ষেপে

| Scope  | কোথায় declare হয়                      | কোথা থেকে access করা যায়    |
| ------ | ----------------------------------- | --------------------- |
| Global | function এর বাইরে                     | package এর সব জায়গা থেকে  |
| Local  | function এর ভিতরে                     | শুধু ওই function এর ভিতরে |
| Block  | `{}` এর ভিতরে (`if`, `for`, `switch`) | শুধু ওই block এর ভিতরে    |

4. **Function Expression or Assign Function in variable**
   - একটা function কে যদি variable-এ assign করা হয়, তাহলে সেটাকে function expression বলা হয়. Function expression এ local scope এ expression এর আগে function invoked করে ফেললে আর কাজ করবে নাহ।
5. **Anonymous Function or IIFE (Immediately Invoked Function Expression)**
   - যে function এর নাম নাই তাই anonymous function. **Anonymous function কে কোনো না কোনো function এর ভিতরে রাখতে হবে অথবা variable এ assign করতে হবে।** Anonymous function runtime এ তৈরি হয়, memory তে temporary থাকে। কোন function কে যদি define করার সাথে সাথে invoked করা হয় তাহলে সেইটা immediately invoked function expression.
6. **First Order Function**
   - যে ফাংশন শুধু সাধারণ মান (value) ইনপুট হিসেবে নেয় এবং সাধারণ মানই ফেরত দেয়। অন্য কোনো ফাংশনকে ইনপুট হিসেবে নেয় না, ফাংশন ফেরতও দেয় না।
7. **Higher Order Function or First Class Function**
   - Higher order function ৩ টা জিনিস follow করেঃ
     - Parameter হিসাবে function কে receive করবে
     - Function return করবে
     - both

8. **Callback Function**
   - Higher Order Function এর ভিতরে parameter হিসেবে যে function পাঠানো হয়, সেটাকেই সাধারণভাবে Callback Function বলে।
9. **First Class Citizen**
    - যাদের variable এ assigen করা যায়, function এর argument হিসাবে পাঠানো যায়, function থেকে return করা যায় তাদের first class citizen বলে। যেহেতু go তে function কে ও return করতে পারি, variable এ assig’ne করতে পারি তাই higher order funtion কে first class function বলা হয়।


