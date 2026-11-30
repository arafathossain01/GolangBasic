<p align="center" style="font-size:30px"><b>Chapter-02</b></p>

---

<p align="center" style="font-size:30px">if-else if-else</p>

শর্ত (condition) অনুযায়ী প্রোগ্রামের কোন অংশ চলবে তা ঠিক করার জন্য Go তে `if`, `else if`, `else` ব্যবহার করা হয়।

```go
if condition1 {
	// condition1 সত্য হলে এই অংশ চলবে
} else if condition2 {
	// condition1 মিথ্যা এবং condition2 সত্য হলে এই অংশ চলবে
} else {
	// কোনো শর্তই সত্য না হলে এই অংশ চলবে
}
```

<h3>গুরুত্বপূর্ণ নিয়ম</h3>

- শর্তের চারপাশে `( )` বন্ধনী লাগে না, তবে `{ }` বন্ধনী **সবসময় বাধ্যতামূলক**।
- `else` বা `else if` অবশ্যই আগের `}` এর **একই লাইনে** লিখতে হবে।
- উপর থেকে নিচে শর্তগুলো একে একে যাচাই হয়। প্রথম যে শর্তটি সত্য হয়, শুধু সেটির অংশ চলে এবং বাকিগুলো বাদ পড়ে।
- শর্ত অবশ্যই `bool` type এর হতে হবে। C/C++ এর মতো `0` বা `1` দিয়ে কাজ চলে না।

<h3>if এর সাথে Short Statement</h3>

`if` এর ভিতরেই একটি variable declare করে শর্ত দেওয়া যায়। ওই variable শুধু `if`, `else if` ও `else` block এর মধ্যে ব্যবহার করা যায়।

```go
if num := 10; num%2 == 0 {
	fmt.Println("Even")
} else {
	fmt.Println("Odd")
}
```

<p align="center" style="font-size:30px">Go: Switch</p>

একটি মানকে একাধিক সম্ভাব্য মানের সাথে মিলিয়ে দেখার জন্য `switch` ব্যবহার করা হয়। অনেকগুলো `else if` এর বদলে এটি কোড পরিষ্কার রাখে।

```go
switch expression {
case value1:
	// expression == value1 হলে চলবে
case value2:
	// expression == value2 হলে চলবে
default:
	// কোনো case না মিললে চলবে
}
```

<h3>গুরুত্বপূর্ণ নিয়ম</h3>

- Go তে প্রতিটি `case` এর শেষে **আলাদা করে `break` লিখতে হয় না**। একটি case মিলে গেলে সেটি চলে এবং `switch` নিজে থেকেই শেষ হয়ে যায়।
- কোনো `case` না মিললে `default` অংশ চলে। `default` ঐচ্ছিক।
- একটি `case` এ কমা দিয়ে একাধিক মান দেওয়া যায়।

```go
switch day {
case 6, 7:
	fmt.Println("Weekend")
default:
	fmt.Println("Weekday")
}
```

<h3>Expression ছাড়া switch</h3>

`switch` এর পরে কোনো expression না দিলে প্রতিটি `case` এ শর্ত লেখা যায়। এটি `if-else if` এর মতো কাজ করে।

```go
marks := 85

switch {
case marks >= 80:
	fmt.Println("A+")
case marks >= 70:
	fmt.Println("A")
default:
	fmt.Println("B or below")
}
```

<h3>fallthrough</h3>

একটি case মিলে গেলে সাধারণত পরের case আর চলে না। `fallthrough` ব্যবহার করলে পরের case এর শর্ত যাচাই না করেই সেটির অংশ চালানো হয়।

```go
switch 1 {
case 1:
	fmt.Println("One")
	fallthrough
case 2:
	fmt.Println("Two")
case 3:
	fmt.Println("Three")
}
```

Output:

```
One
Two
```

---

<p align="center" style="font-size:30px">Go: for loop ও range</p>

একই কাজ বারবার করার জন্য loop ব্যবহার করা হয়। Go তে loop এর জন্য একটাই keyword আছে: `for`। অন্য ল্যাংগুয়েজের `while` বা `do-while` এর কাজও `for` দিয়েই করা যায়। এছাড়া collection এর উপর দিয়ে ঘুরতে `range` ব্যবহার করা হয়।

<h3>for loop </h3>

**১. Classic for loop (তিন অংশ বিশিষ্ট)**

```go
for initialization; condition; post {
	// loop এর কাজ
}
```

- **initialization:** loop শুরুর আগে একবার চলে (যেমন `i := 0`)
- **condition:** প্রতিবার loop চলার আগে যাচাই হয়। সত্য হলে loop চলে
- **post:** প্রতিবার loop এর কাজ শেষে চলে (যেমন `i++`)

```go
package main

import "fmt"

func main() {
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}
}
```

Output:

```
1
2
3
4
5
```

**২. while এর মতো for loop**

শুধু condition দিলে `for` অন্য ল্যাংগুয়েজের `while` এর মতো কাজ করে।

```go
i := 1

for i <= 5 {
	fmt.Println(i)
	i++
}
```

**৩. Infinite loop**

কোনো condition না দিলে loop অনন্তকাল চলে। `break` দিয়ে এটি থামাতে হয়।

```go
for {
	fmt.Println("Running...")
	break
}
```

<h3>গুরুত্বপূর্ণ নিয়ম</h3>

- শর্তের চারপাশে `( )` লাগে না, তবে `{ }` বাধ্যতামূলক।
- `{` অবশ্যই `for` এর একই লাইনে লিখতে হবে।
- `i := 0` এভাবে loop এর ভিতরে declare করা variable শুধু ওই loop এর মধ্যেই ব্যবহার করা যায়।

<h3>break ও continue</h3>

| Keyword    | কাজ                                                |
| ---------- | ------------------------------------------------- |
| `break`    | loop সম্পূর্ণ থামিয়ে বেরিয়ে আসে                             |
| `continue` | বর্তমান iteration এর বাকি অংশ বাদ দিয়ে পরের iteration এ যায় |

```go
for i := 1; i <= 5; i++ {
	if i == 2 {
		continue // 2 বাদ যাবে
	}
	if i == 4 {
		break // 4 এ এসে loop থামবে
	}
	fmt.Println(i)
}
```

Output:

```
1
3
```

<h3>range</h3>

`range` দিয়ে array, slice, string, map ও channel এর উপর দিয়ে একে একে ঘোরা যায়। প্রতিবার সাধারণত দুটি মান পাওয়া যায়: **index (বা key)** এবং **value**।

```go
for index, value := range collection {
	// কাজ
}
```

**Slice / Array এর উপর range**

```go
fruits := []string{"Apple", "Banana", "Mango"}

for index, value := range fruits {
	fmt.Println(index, value)
}
```

**শুধু index বা শুধু value নেওয়া**

যে মানটি দরকার নেই, তার জায়গায় `_` (blank identifier) লিখতে হয়। কারণ Go তে ব্যবহার না করা variable রাখা যায় না।

```go
// শুধু value
for _, value := range fruits {
	fmt.Println(value)
}

// শুধু index
for index := range fruits {
	fmt.Println(index)
}
```

**String এর উপর range**

string এর উপর range করলে প্রতিটি অক্ষরের **byte position** এবং **rune (Unicode character)** পাওয়া যায়।

```go
for index, char := range "Go" {
	fmt.Println(index, string(char))
}
```

**Map এর উপর range**

map এ index এর বদলে **key** ও **value** পাওয়া যায়।

```go
marks := map[string]int{
	"Rahim": 80,
	"Karim": 75,
}

for name, mark := range marks {
	fmt.Println(name, mark)
}
```

> **লক্ষ্য করুন:** map এর উপর range করলে elements কোন ক্রমে আসবে তার নিশ্চয়তা নেই। প্রতিবার ক্রম আলাদা হতে পারে।

**সংখ্যার উপর range (Go 1.22+)**

নতুন Go version এ একটি পূর্ণসংখ্যার উপরও সরাসরি `range` করা যায়।

```go
for i := range 3 {
	fmt.Println(i)
}
```

<h3>for বনাম range</h3>

| বিষয় | classic `for` | `for range` |
|-------|---------------|-------------|
| কখন ব্যবহার করবো | নির্দিষ্ট সংখ্যক বার বা শর্ত অনুযায়ী ঘুরতে | collection এর সব element এর উপর ঘুরতে |
| Index নিয়ন্ত্রণ | নিজে নিয়ন্ত্রণ করতে হয় (`i++`) | Go নিজে থেকেই করে |
| ভুলের সম্ভাবনা | index ভুল হলে out of range error হতে পারে | তুলনামূলক নিরাপদ |
| Map এর উপর | ব্যবহার করা যায় না | ব্যবহার করা যায় |