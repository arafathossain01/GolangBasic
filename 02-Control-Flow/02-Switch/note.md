## Go: Switch

একটি মানকে একাধিক সম্ভাব্য মানের সাথে মিলিয়ে দেখার জন্য `switch` ব্যবহার করা হয়। অনেকগুলো `else if` এর বদলে এটি কোড পরিষ্কার রাখে।

### Syntax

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

### গুরুত্বপূর্ণ নিয়ম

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

### Expression ছাড়া switch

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

### fallthrough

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