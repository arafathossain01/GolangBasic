<p align="center" style="font-size:30px"><b>Chapter-01</b></p>

---

<p align="center" style="font-size:30px">Introduction</p>

<h3>পরিচিতি</h3>
<p>গোল্যাং (Golang) একটি প্রোগ্রামিং ল্যাংগুয়েজ, যা ২০০৯ সালে গুগল তৈরি করে। এটি একটি আধুনিক ল্যাংগুয়েজ, যা দ্রুত ও স্কেলেবল সফটওয়্যার তৈরির জন্য ডিজাইন করা হয়েছে। এটি একটি কম্পাইলড ল্যাংগুয়েজ (C/C++ এর মতো)।</p>

<h3>Go এর বৈশিষ্ট্য</h3>

- **স্ট্যাটিক্যালি টাইপড:** প্রোগ্রাম রান করার আগেই ডাটা টাইপ নির্ধারিত হয়ে যায়।
- **প্যাকেজ বেইজড:** Go একটি প্যাকেজ বেইজড ল্যাংগুয়েজ।

<h3>Go এর ব্যবহার</h3>

- **ওয়েব ডেভেলপমেন্ট:** যেকোনো ওয়েব অ্যাপ্লিকেশন, ওয়েব সার্ভার ও APIs তৈরিতে। এছাড়া বর্তমানের বহুল জনপ্রিয় মাইক্রোসার্ভিস আর্কিটেকচারের জন্যও।
- **সিস্টেম সফটওয়্যার:** যেমন অপারেটিং সিস্টেম, ডিভাইস ড্রাইভার ও নেটওয়ার্ক প্রটোকল।
- **কনকারেন্ট সিস্টেম:** Go এর নিজস্ব কনকারেন্সি সাপোর্ট থাকায় ডিস্ট্রিবিউটেড সিস্টেম, ডাটা পাইপলাইনিং ও স্ট্রিমিং অ্যাপ্লিকেশন বানানোর কাজে।
- **নেটওয়ার্ক অ্যাপ্লিকেশন:** সার্ভার, প্রক্সি ও লোড ব্যালেন্সারের মতো অ্যাপ্লিকেশনের জন্য।
- **DevOps ও ক্লাউড:** নানান DevOps ও ক্লাউড অ্যাপ্লিকেশনের জন্য।

<h3>টোকেন (Token)</h3>
<p>একটি প্রোগ্রাম বিভিন্ন টোকেন নিয়ে গঠিত। প্রোগ্রামে identifier, keyword, constant, string কিংবা symbol, সবকিছুই এক একটি টোকেন।</p>

```go
fmt.Println("Hello world!")
```
| টোকেন নম্বর | টোকেন              |
| -------- | ---------------- |
| token 1  | `fmt`            |
| token 2  | `.`              |
| token 3  | `Println`        |
| token 4  | `(`              |
| token 5  | `"Hello world!"` |
| token 6  | `)`              |
 
<h3>প্যাকেজ সংক্রান্ত নিয়ম</h3>

- একই folder এ একাধিক file থাকলে তাদের package name একই থাকতে হবে এবং সব file একসাথে run করতে হবে।
- custom package এর নাম তার folder অনুসারে হবে।

<h3>প্রয়োজনীয় কমান্ড</h3>

| কাজ                                   | কমান্ড                       |
| ------------------------------------ | -------------------------- |
| File compile করা                      | `go build file_name.go`    |
| Compile করার পর run করা                | `./file_name`              |
| একটি file run করা                      | `go run file_name.go`      |
| একাধিক file run করা                     | `go run file1.go file2.go` |
| Dependency ম্যানেজমেন্টের জন্য module তৈরি করা | `go mod init module_name`  |

---

<p align="center" style="font-size:30px">Variables</p>

<h3>Go Keywords</h3>

<p>Keywords হলো reserved word, যেগুলোর Go ল্যাংগুয়েজে আগে থেকেই নির্দিষ্ট অর্থ ঠিক করা আছে। এগুলো identifier (যেমন variable বা function এর নাম) হিসেবে ব্যবহার করা যায় না।

Go তে মোট **২৫টি** keyword আছে।</p>

```
break      case       chan       const      continue
default    defer      else       fallthrough for
func       go         goto       if         import
interface  map        package    range      return
select     struct     switch     type       var
```

<h3> Go Variables </h3>
<p>A variable is a named storage location in a computer's memory used to hold data values that a program can access and change. Go is strict and clear about how variables are declared and assigned.</p>

<h3>Variable Declare করার নিয়ম</h3>

1. **var**
   
   `var` ব্যবহার করলে variable declare করে পরে value দেওয়া যায়।

```go
var age int // static type
age = 25

var name = "Rahim" // type inferred
```

2. **=:**
   
   `:=` ব্যবহার করলে এক লাইনে declare + assign করতে হয়। এটি **শুধু function এর ভিতরে** কাজ করে।

```go
func main() {
	city := "Dhaka"
	year := 2026
}
```

3. **Const**
   
   `const` দিয়ে কোনো variable declare করলে ওই variable এর মান আর পরিবর্তন করা যায় না।

```go
const pi = 3.1416
```

<h3>Global Variable ও Grouped Constant</h3>

<p>সব function এর বাইরে কোনো variable declare করলে তাকে <b>global variable</b> বলে। </p>

<p>সব constant value গুলোকে আমরা একটা `const` block এর ভিতরে রাখতে পারি, this is called grouped constant.</p>

```go
const (
	num1 int    = 20
	str  string = "Hello"
)
```

<h3>Zero Value (Default Value)</h3>

<p>Go তে variable declare করে assign না করলে Go নিজে নিজেই default value assign করে দেয়।</p>

- Go does not allow uninitialized variables.
- Every variable gets a zero value automatically.
- No garbage/undefined values like C/C++.
- Helps avoid runtime errors.

<h3>Common Zero Values</h3>

| Type      | Zero Value |
| --------- | ---------- |
| `int`     | `0`        |
| `float`   | `0.0`      |
| `string`  | `""`       |
| `bool`    | `false`    |
| `pointer` | `nil`      |

---

<p align="center" style="font-size:30px">DataTypes</p>

<h3>Go Data Types</h3>
<p>Go একটি statically typed ল্যাংগুয়েজ, তাই প্রতিটি variable এর একটি নির্দিষ্ট data type থাকে। <br>Go তে data type কে ৪ ভাগে ভাগ করা যায়:</p>

<h3>১. Basic / Primitive DataType</h3>

**Integer (পূর্ণসংখ্যা)**
- Signed Integer (ঋণাত্মক ও ধনাত্মক দুটোই)

| Type | বিবরণ | Range |
|------|--------|-------|
| `int` | platform-dependent signed integer (32-bit system এ 32 bit, 64-bit system এ 64 bit) | system অনুযায়ী |
| `int8` | 8 bit signed integer | -128 to 127 |
| `int16` | 16 bit signed integer | -32,768 to 32,767 |
| `int32` | 32 bit signed integer | -2,147,483,648 to 2,147,483,647 |
| `int64` | 64 bit signed integer | -9,223,372,036,854,775,808 to 9,223,372,036,854,775,807 |

- Unsigned Integer (শুধু 0 ও ধনাত্মক)

| Type | বিবরণ | Range |
|------|--------|-------|
| `uint` | platform-dependent unsigned integer (32 বা 64 bit) | 0 ও ধনাত্মক সংখ্যা |
| `uint8` | 8 bit unsigned integer | 0 to 255 |
| `uint16` | 16 bit unsigned integer | 0 to 65,535 |
| `uint32` | 32 bit unsigned integer | 0 to 4,294,967,295 |
| `uint64` | 64 bit unsigned integer | 0 to 18,446,744,073,709,551,615 |
| `uintptr` | pointer value ধরে রাখার মতো বড় unsigned integer | system অনুযায়ী |

**Alias Type**

| Type | বিবরণ |
|------|--------|
| `byte` | `uint8` এর alias, raw data এর জন্য ব্যবহৃত হয় |
| `rune` | `int32` এর alias, Unicode character (code point) এর জন্য ব্যবহৃত হয় |

**Floating Point (দশমিক সংখ্যা)**

| Type | বিবরণ |
|------|--------|
| `float32` | 32 bit floating point number (প্রায় ৭ দশমিক অঙ্কের precision) |
| `float64` | 64 bit floating point number (প্রায় ১৫ দশমিক অঙ্কের precision), দশমিক সংখ্যার জন্য **default** |

**Complex Number**

| Type | বিবরণ |
|------|--------|
| `complex64` | দুটি `float32` অংশ নিয়ে গঠিত complex number (real ও imaginary) |
| `complex128` | দুটি `float64` অংশ নিয়ে গঠিত complex number, complex number এর জন্য **default** |

**Boolean ও String**

| Type | বিবরণ |
|------|--------|
| `bool` | boolean, মান হয় `true` অথবা `false` |
| `string` | byte এর ক্রম, সাধারণত UTF-8 text। string **immutable**, অর্থাৎ তৈরির পর এর ভিতরের মান বদলানো যায় না |

```go
var age int = 25
var price float64 = 99.5
var isOpen bool = true
var name string = "Go"
var letter rune = 'A'
var data byte = 255
```

<h3>২. Aggregate / Composite DataType</h3>

একাধিক মান একসাথে ধরে রাখার জন্য বা বিশেষ ধরনের কাজের জন্য যেসব type ব্যবহার করা হয়।

| Type | সংক্ষিপ্ত পরিচয় |
|------|------------------|
| Array | একই type এর নির্দিষ্ট সংখ্যক মানের সমষ্টি |
| Slice | একই type এর পরিবর্তনশীল দৈর্ঘ্যের মানের সমষ্টি |
| Struct | বিভিন্ন type এর field নিয়ে গঠিত নিজস্ব type |
| Map | key-value জোড়ার সমষ্টি |
| Function | function কেও একটি type হিসেবে ব্যবহার করা যায় |
| Channel | goroutine গুলোর মধ্যে ডাটা আদান-প্রদানের মাধ্যম |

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

<h3>৩. Pointer (Reference Type)</h3>

Pointer অন্য একটি value এর **memory address** জমা রাখে।

- `&` চিহ্ন দিয়ে কোনো variable এর address পাওয়া যায়।
- `*` চিহ্ন দিয়ে ওই address এ থাকা মান পাওয়া যায় (dereference)।

```go
x := 10
p := &x

fmt.Println(*p) // 10
```

<h3>৪. Interface Type</h3>

Interface হলো method এর একটি সেট, যা কোনো type implement করতে পারে।

```go
type Speaker interface {
	Speak()
}
```
