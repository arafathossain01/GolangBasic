# Go Keywords
 
Keywords হলো reserved word, যেগুলোর Go ল্যাংগুয়েজে আগে থেকেই নির্দিষ্ট অর্থ ঠিক করা আছে। এগুলো identifier (যেমন variable বা function এর নাম) হিসেবে ব্যবহার করা যায় না।
 
Go তে মোট **২৫টি** keyword আছে।
 
---
 
## সব Keywords
 
```
break      case       chan       const      continue
default    defer      else       fallthrough for
func       go         goto       if         import
interface  map        package    range      return
select     struct     switch     type       var
```

# Go Variables

A variable is a named storage location in a computer's memory used to hold data values that a program can access and change. Go is strict and clear about how variables are declared and assigned.

---

## Variable Declare করার ৩টি উপায়

1. `var`
2. `:=`
3. `const`

### `var`

`var` ব্যবহার করলে variable declare করে পরে value দেওয়া যায়।

```go
var age int // static type
age = 25

var name = "Rahim" // type inferred
```

### `:=` (Short Declaration)

`:=` ব্যবহার করলে এক লাইনে declare + assign করতে হয়। এটি **শুধু function এর ভিতরে** কাজ করে।

```go
func main() {
	city := "Dhaka"
	year := 2026
}
```

### `const`

`const` দিয়ে কোনো variable declare করলে ওই variable এর মান আর পরিবর্তন করা যায় না।

```go
const pi = 3.1416
```

---

## Difference between `var` and `:=`

| Feature | `var` | `:=` |
|---------|-------|------|
| Scope | Global + Local | Only Local |
| Style | Full declaration | Shortcut |
| Type | Explicit / Inferred | Always Inferred |
| Usage | Everywhere | Inside function only |

--- 

## Global Variable ও Grouped Constant

সব function এর বাইরে কোনো variable declare করলে তাকে **global variable** বলে।

সব constant value গুলোকে আমরা একটা `const` block এর ভিতরে রাখতে পারি, this is called grouped constant.

```go
const (
	num1 int    = 20
	str  string = "Hello"
)
```

---

## Zero Value (Default Value)

Go তে variable declare করে assign না করলে Go নিজে নিজেই default value assign করে দেয়।

- Go does not allow uninitialized variables.
- Every variable gets a zero value automatically.
- No garbage/undefined values like C/C++.
- Helps avoid runtime errors.

### Common Zero Values

| Type | Zero Value |
|------|------------|
| `int` | `0` |
| `float` | `0.0` |
| `string` | `""` |
| `bool` | `false` |
| `pointer` | `nil` |

```go
var a int
var b string
var c bool

fmt.Println(a, b, c) // 0  false
```