# Go Data Types

Go একটি statically typed ল্যাংগুয়েজ, তাই প্রতিটি variable এর একটি নির্দিষ্ট data type থাকে।

Go তে data type কে ৪ ভাগে ভাগ করা যায়:

1. Basic / Primitive DataType
2. Aggregate / Composite DataType
3. Reference Type (Pointer)
4. Interface Type

---

## ১. Basic / Primitive DataType

### Integer (পূর্ণসংখ্যা)

#### Signed Integer (ঋণাত্মক ও ধনাত্মক দুটোই)

| Type | বিবরণ | Range |
|------|--------|-------|
| `int` | platform-dependent signed integer (32-bit system এ 32 bit, 64-bit system এ 64 bit) | system অনুযায়ী |
| `int8` | 8 bit signed integer | -128 to 127 |
| `int16` | 16 bit signed integer | -32,768 to 32,767 |
| `int32` | 32 bit signed integer | -2,147,483,648 to 2,147,483,647 |
| `int64` | 64 bit signed integer | -9,223,372,036,854,775,808 to 9,223,372,036,854,775,807 |

#### Unsigned Integer (শুধু 0 ও ধনাত্মক)

| Type | বিবরণ | Range |
|------|--------|-------|
| `uint` | platform-dependent unsigned integer (32 বা 64 bit) | 0 ও ধনাত্মক সংখ্যা |
| `uint8` | 8 bit unsigned integer | 0 to 255 |
| `uint16` | 16 bit unsigned integer | 0 to 65,535 |
| `uint32` | 32 bit unsigned integer | 0 to 4,294,967,295 |
| `uint64` | 64 bit unsigned integer | 0 to 18,446,744,073,709,551,615 |
| `uintptr` | pointer value ধরে রাখার মতো বড় unsigned integer | system অনুযায়ী |

#### Alias Type

| Type | বিবরণ |
|------|--------|
| `byte` | `uint8` এর alias, raw data এর জন্য ব্যবহৃত হয় |
| `rune` | `int32` এর alias, Unicode character (code point) এর জন্য ব্যবহৃত হয় |

### Floating Point (দশমিক সংখ্যা)

| Type | বিবরণ |
|------|--------|
| `float32` | 32 bit floating point number (প্রায় ৭ দশমিক অঙ্কের precision) |
| `float64` | 64 bit floating point number (প্রায় ১৫ দশমিক অঙ্কের precision), দশমিক সংখ্যার জন্য **default** |

### Complex Number

| Type | বিবরণ |
|------|--------|
| `complex64` | দুটি `float32` অংশ নিয়ে গঠিত complex number (real ও imaginary) |
| `complex128` | দুটি `float64` অংশ নিয়ে গঠিত complex number, complex number এর জন্য **default** |

### Boolean ও String

| Type | বিবরণ |
|------|--------|
| `bool` | boolean, মান হয় `true` অথবা `false` |
| `string` | byte এর ক্রম, সাধারণত UTF-8 text। string **immutable**, অর্থাৎ তৈরির পর এর ভিতরের মান বদলানো যায় না |

### উদাহরণ

```go
var age int = 25
var price float64 = 99.5
var isOpen bool = true
var name string = "Go"
var letter rune = 'A'
var data byte = 255
```

---

## ২. Composite DataType

একাধিক মান একসাথে ধরে রাখার জন্য বা বিশেষ ধরনের কাজের জন্য যেসব type ব্যবহার করা হয়।

| Type | সংক্ষিপ্ত পরিচয় |
|------|------------------|
| Array | একই type এর নির্দিষ্ট সংখ্যক মানের সমষ্টি |
| Slice | একই type এর পরিবর্তনশীল দৈর্ঘ্যের মানের সমষ্টি |
| Struct | বিভিন্ন type এর field নিয়ে গঠিত নিজস্ব type |
| Map | key-value জোড়ার সমষ্টি |
| Function | function কেও একটি type হিসেবে ব্যবহার করা যায় |
| Channel | goroutine গুলোর মধ্যে ডাটা আদান-প্রদানের মাধ্যম |

### উদাহরণ

```go
arr := [3]int{1, 2, 3}                 // Array
sl := []int{1, 2, 3}                   // Slice
m := map[string]int{"Rahim": 80}       // Map
ch := make(chan int)                   // Channel

type Student struct {                  // Struct
	Name string
	Age  int
}
```

---

## ৩. Pointer (Reference Type)

Pointer অন্য একটি value এর **memory address** জমা রাখে।

- `&` চিহ্ন দিয়ে কোনো variable এর address পাওয়া যায়।
- `*` চিহ্ন দিয়ে ওই address এ থাকা মান পাওয়া যায় (dereference)।

```go
x := 10
p := &x

fmt.Println(*p) // 10
```

---

## ৪. Interface

Interface হলো method এর একটি সেট, যা কোনো type implement করতে পারে।

```go
type Speaker interface {
	Speak()
}
```

---

## সংক্ষেপে

| ধরন | অন্তর্ভুক্ত type |
|-----|------------------|
| Basic / Primitive | `int`, `uint`, `float`, `complex`, `bool`, `string`, `byte`, `rune` |
| Composite | Array, Slice, Struct, Map, Function, Channel |
| Reference | Pointer |
| Interface | `interface` |