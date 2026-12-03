<h1 align="center">GO Internal Memory</h1>

Go যখন run হয় তখন দুইটা phase এ run হয়। 

1. **Compilation phase**; compile phase is create on compile time.
2. **Execution phase**; execution phase is create on run time.
   
Compilation phase এ go এর সব code গুলা আগে binary তে রূপান্তরিত হয়। এরপর execution phase শুরু হয়। 

Go এর internal memory ৪ ভাগে বিভক্তঃ
- **Code Segment**
- **Data Segment**
- **Stack**
- **Heap**

Heap memory কে manage করার জন্য একটা **Garbage Collector (GC)** থাকে। 

<div>
<img src="./images/internal_memory_structure.png">
<p align="center"><em>GO Internal Memory Structure</em></p>
</div>

<h3>Code Segment</h3>

code segment এ program এর **compiled machine instructions** থাকে, এখানে যা যা থাকবে তা সব **compile time** এই store হবে। এখানে সাধারণত থাকেঃ 

- Function code
- Program instruction 
- Constant values (read only)
- Structure

<h3>Data Segment</h3>

data segment এ **global** এবং **static data** store হয়, এখানে যা যা store হবে সব **run time** এ store হবে। এখানে সাধারণত থাকেঃ

- Global variable
- Package level variable
  
<h3>Stack</h3>

যখন code segment থেকে কোন function execute হয়, তখন সেই function এর execution data stack এ যায়। stack এ থাকেঃ

- Local variable
- Function parameter 
- Return address
- Temporary data

> প্রতিটি function call stack এ একটি  নির্দিষ্ট জায়গা দখল করে, যাকে Stack Frame বলে। যখন function এর কাজ শেষ হয় তখন stack frame automatically remove হয়ে যায় এটাকে stack pop বলা হয়।

<div>
<img src="./images/stack_frame.png">
<p align="center"><em>Stack Frame visualization</em></p>
</div>

<h3>Heap</h3>

**If you want to understand heap memory, you must first understand <a href="../04-Functions/note.md">functions</a>**

Heap এ dynamic memory allocation হয়। যে data runtime এ তৈরি হয় এবং function execution এরপর ও ব্যবহার দরকার হয় সেই data গুলা heap memory তে যায়। 

```go
package main

import "fmt"

const a = 10
var p = 100

func outer() func() {
	money := 100
	age := 30
	fmt.Println("Age =", age)

	show := func() {
		money = money + a + p
		fmt.Println(money)
	}
	return show
}

func call() {
	incr1 := outer()
	incr1()
	incr1()
}

func main() {
	call()
}

func init() {
	fmt.Println("=== Blank ===")
}
```

<div>
<img src="./images/heap_simulation_1.png">
<p align="center"><em>Heap Simulation 01</em></p>
</div>

<p>প্রথমে init() function invoked হবে এবং init()-এর stack frame তৈরি হবে। init()-এর কাজ শেষ হলে এটি আর execute হবে না এবং stack frame থেকে pop হয়ে যাবে। এরপর main() function invoked হবে। main()-এর ভিতর থেকে call() function invoked হবে। call()-এর জন্য একটি stack frame তৈরি হবে এবং call()-এর execution শুরু হবে। এরপর call() function-এর ভিতর থেকে প্রথমবার outer() function invoked হবে। outer() invoked হওয়ার পর outer()-এর stack frame-এ money = 100 এবং age = 30 তৈরি হবে। এরপর Age = 30 print হবে। এরপর show নামে একটি anonymous function তৈরি হবে।</p>

<div>
<img src="./images/heap_simulation_2.png">
<p align="center"><em>Heap Simulation 02</em></p>
</div>

<p> show function-এর ভিতরে money ব্যবহার করা হচ্ছে, কিন্তু money show function-এর নিজের local variable নয়। money তার parent function outer()-এর variable। তাই show function money-কে capture করবে এবং show একটি <b>closure</b> হিসেবে কাজ করবে। এরপর outer() show closure-টিকে return করবে। যেহেতু show closure পরবর্তীতে money ব্যবহার করবে, তাই money-এর lifetime outer() function শেষ হওয়ার পরেও প্রয়োজন হবে। Go compiler-এর <b>escape analysis</b> compile time-এ বিষয়টি বুঝতে পারে এবং money-কে এমনভাবে allocate করে যাতে outer() return করার পরেও closure-এর মাধ্যমে money access করা যায়। সাধারণত এর জন্য heap allocation প্রয়োজন হয়।এরপর outer() return করার পরে: incr1 := outer() এই statement-এর মাধ্যমে incr1 প্রথম outer() call থেকে return হওয়া show closure-টিকে ধরে রাখবে। এখন incr1-এর সাথে প্রথম outer() call-এর captured money যুক্ত আছে, যার initial value 100। এরপর প্রথমবার: incr1() invoke করা হবে। এতে প্রথম show closure-এর code execute হবে এবং captured money access করবে। তখন: money = 100 + 100 + 100 = 300, 300 print হবে। <br>
এরপর আবার: incr1() invoke করা হলে নতুন কোনো money তৈরি হবে না। আগের সেই একই captured money variable access হবে। এবার: money = 300 + 100 + 100 = 500 তাই 500 print হবে। এখন পর্যন্ত প্রথম outer() call-এর closure-এর state হলো:<br>
incr1 → show closure → money = 500<br>
এরপর call() function-এর ভিতরে আবার: incr2 := outer() execute হবে। এখানে গুরুত্বপূর্ণ বিষয় হলো, outer() এবার আবার নতুন করে execute হচ্ছে। তাই নতুন একটি stack frame তৈরি হবে এবং সেখানে নতুন money = 100 এবং নতুন age = 30 তৈরি হবে। আবার Age = 30 print হবে এবং নতুন একটি show closure তৈরি হবে। এই নতুন show closure নতুন money variable-কে capture করবে। এরপর outer() নতুন show closure-টিকে return করবে এবং incr2 সেই নতুন closure-টিকে ধরে রাখবে। তাই এখন আমাদের কাছে দুইটি আলাদা closure আছে:<br>
incr1 → প্রথম show closure → প্রথম money = 500<br>
incr2 → দ্বিতীয় show closure → দ্বিতীয় money = 100<br>
এরপর: incr2() invoke করা হবে। incr2 দ্বিতীয় outer() call থেকে পাওয়া নতুন closure-কে execute করবে। এই closure তার নিজের captured money access করবে। দ্বিতীয় money-এর initial value 100, তাই: <em>money = 100 + 100 + 100 = 300</em> তাই 300 print হবে। এখানে সবচেয়ে গুরুত্বপূর্ণ বিষয় হলো, incr1 এবং incr2 একই money variable ব্যবহার করছে না। কারণ outer() দুইবার execute হয়েছে এবং প্রতিবার নতুন money variable এবং নতুন closure তৈরি হয়েছে।<br>
তাই final state conceptually হবে:<br>
incr1 → closure 1 → money = 500<br>
incr2 → closure 2 → money = 300<br>
অর্থাৎ incr1() call করলে incr1-এর নিজের captured money পরিবর্তন হবে এবং incr2() call করলে incr2-এর নিজের captured money পরিবর্তন হবে। তারা একে অপরের money-কে effect করবে না।<br>
শেষে call() function-এর execution শেষ হবে এবং incr1 ও incr2 local references আর থাকবে না। যদি এই closures-এর অন্য কোনো reachable reference না থাকে, তাহলে তাদের captured state আর reachable থাকবে না। পরবর্তীতে Go Garbage Collector সেই unreachable heap memory reclaim করতে পারবে।
</p>