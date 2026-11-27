# Go: for loop ও range

একই কাজ বারবার করার জন্য loop ব্যবহার করা হয়। Go তে loop এর জন্য একটাই keyword আছে: `for`। অন্য ল্যাংগুয়েজের `while` বা `do-while` এর কাজও `for` দিয়েই করা যায়। এছাড়া collection এর উপর দিয়ে ঘুরতে `range` ব্যবহার করা হয়।

---

## for loop

### ১. Classic for loop (তিন অংশ বিশিষ্ট)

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

### ২. while এর মতো for loop

শুধু condition দিলে `for` অন্য ল্যাংগুয়েজের `while` এর মতো কাজ করে।

```go
i := 1

for i <= 5 {
	fmt.Println(i)
	i++
}
```

### ৩. Infinite loop

কোনো condition না দিলে loop অনন্তকাল চলে। `break` দিয়ে এটি থামাতে হয়।

```go
for {
	fmt.Println("Running...")
	break
}
```

### গুরুত্বপূর্ণ নিয়ম

- শর্তের চারপাশে `( )` লাগে না, তবে `{ }` বাধ্যতামূলক।
- `{` অবশ্যই `for` এর একই লাইনে লিখতে হবে।
- `i := 0` এভাবে loop এর ভিতরে declare করা variable শুধু ওই loop এর মধ্যেই ব্যবহার করা যায়।

---

## break ও continue

| Keyword | কাজ |
|---------|-----|
| `break` | loop সম্পূর্ণ থামিয়ে বেরিয়ে আসে |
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

---

## range

`range` দিয়ে array, slice, string, map ও channel এর উপর দিয়ে একে একে ঘোরা যায়। প্রতিবার সাধারণত দুটি মান পাওয়া যায়: **index (বা key)** এবং **value**।

### Syntax

```go
for index, value := range collection {
	// কাজ
}
```

### Slice / Array এর উপর range

```go
fruits := []string{"Apple", "Banana", "Mango"}

for index, value := range fruits {
	fmt.Println(index, value)
}
```

Output:

```
0 Apple
1 Banana
2 Mango
```

### শুধু index বা শুধু value নেওয়া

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

### String এর উপর range

string এর উপর range করলে প্রতিটি অক্ষরের **byte position** এবং **rune (Unicode character)** পাওয়া যায়।

```go
for index, char := range "Go" {
	fmt.Println(index, string(char))
}
```

Output:

```
0 G
1 o
```

### Map এর উপর range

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

### সংখ্যার উপর range (Go 1.22+)

নতুন Go version এ একটি পূর্ণসংখ্যার উপরও সরাসরি `range` করা যায়।

```go
for i := range 3 {
	fmt.Println(i)
}
```

Output:

```
0
1
2
```

---

## for বনাম range

| বিষয় | classic `for` | `for range` |
|-------|---------------|-------------|
| কখন ব্যবহার করবো | নির্দিষ্ট সংখ্যক বার বা শর্ত অনুযায়ী ঘুরতে | collection এর সব element এর উপর ঘুরতে |
| Index নিয়ন্ত্রণ | নিজে নিয়ন্ত্রণ করতে হয় (`i++`) | Go নিজে থেকেই করে |
| ভুলের সম্ভাবনা | index ভুল হলে out of range error হতে পারে | তুলনামূলক নিরাপদ |
| Map এর উপর | ব্যবহার করা যায় না | ব্যবহার করা যায় |