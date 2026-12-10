<p align="center" style="font-size:30px"><b>Chapter-04</b></p>

---

<p align="center" style="font-size:28px">GO Closure</p>

```go
package main

import "fmt"

const a = 10

var p = 100

func outer() func() {
	money := 100
	age := 30
	fmt.Println("Age :", age)

	show := func() {
		money = money + a + p
		fmt.Println("Money :", money)
	}
	return show
}

func call() {
	incr1 := outer()
	incr1()
	incr1()

	incr2 := outer()
	incr2()
	incr2()
}

func main() {
	fmt.Println("===Bank===")
	call()
}
```

<div>
<img src="./images/closure1.png">
<p align="center"><em>closure- 01</em></p>
</div>

1. **Compile time:** outer, call, main, show এর body আর constant এর মান a = 10 `code segment` এ গেলো। p = 100 `data segment` এ গেলো। *(চিত্রে একটা ছোট ভুল আছে p = 100 এইটা লিখা নাই কিন্তু এইটা হবে। )*
   
    **Execution শুরু:**

2. main frame তৈরি হলো, ছাপলো ===Bank===, তারপর call() চলায় call frame তৈরি হলো। incr1 আর incr2 এখনো খালি।
3. **incr1 := outer():** outer frame তৈরি হলো। money যদিও একটা সাধারণ local variable মনে হয়, কিন্তু show তাকে বদলায় আর show outer থেকে বেরিয়ে যাবে। তাই compiler money কে **escape analysis** করে  শুরু থেকেই stack এ না রেখে heap এ রাখে (m1 = 100), আর outer frame এ শুধু তার ঠিকানা (pointer) থাকে। age কেউ ব্যবহার করে না, তাই সে stack এই থাকে। Output: Age : 30
4. **show := func() {...}:** heap এ closure c1 তৈরি হলো। ভিতরে show এর code এর reference আর m1 এর ঠিকানা আছে। outer frame এর show এখন c1 কে ধরে আছে।

---

<div>
<img src="./images/closure2.png">
<p align="center"><em>closure- 02</em></p>
</div> 

5. **return show:** outer frame pop হলো, age আর pointer গায়েব। কিন্তু m1 আর c1 heap এ বেঁচে আছে, আর call এর incr1 এখন c1 কে ধরে আছে।
   
---

<div>
<img src="./images/closure3.png">
<p align="center"><em>closure- 03</em></p>
</div>

6. **incr1() প্রথমবার:** show frame তৈরি হলো, কিন্তু তার নিজের কোনো local variable নেই। money = money + a + p এ closure এর pointer ধরে m1 পড়া হলো (100), সাথে a = 10 আর p = 100 (data segment থেকে), যোগফল 210 আবার m1 এ লেখা হলো। Output: Money : 210

---

<div>
<img src="./images/closure4.png">
<p align="center"><em>closure- 04</em></p>
</div>

7. show frame pop হলো, আর incr1() দ্বিতীয়বার চলতে নতুন show frame তৈরি হলো। এবার m1 এ আগের 210 ই আছে, তাই 210 + 10 + 100 = 320 হয়ে m1 বদলে গেলো। এটাই আগের code এর সাথে মূল পার্থক্য: মান জমা থাকছে। Output: Money : 320

---

<div>
<img src="./images/closure5.png">
<p align="center"><em>closure- 05</em></p>
<div>	

8. **incr2 := outer():** show frame pop হলো। আবার নতুন outer frame তৈরি হলো, এবার heap এ আলাদা m2 = 100 আর closure c2 তৈরি হলো, যার pointer m2 কে ধরে আছে। c1 আর c2 পুরোপুরি আলাদা। Output: Age : 30

---

<div>
<img src="./images/closure6.png">
<p align="center"><em>closure- 06</em></p>
<div>

9. **return show:** outer frame pop হলো, আর incr2 এখন c2 কে ধরে আছে।

---

<div>
<img src="./images/closure7.png">
<p align="center"><em>closure- 07</em></p>
<div>

10. **incr2() প্রথমবার:** c2 এর pointer ধরে m2 (100) পড়ে 100 + 10 + 100 = 210 হয়ে m2 তে লেখা হলো। m1 কে এটা ছোঁয়নি, সে 320 ই আছে। Output: Money : 210

---

<div>
<img src="./images/closure8.png">
<p align="center"><em>closure- 08</em></p>
<div>

11. **incr2() দ্বিতীয়বার:** m2 এখন 210, তাই 210 + 10 + 100 = 320। incr1 এর মতোই incr2 এর নিজের আলাদা counter। Output: Money : 320
 
---

<div>
<img src="./images/closure9.png">
<p align="center"><em>closure- 09</em></p>
<div>

12. call শেষ হওয়ায় call frame pop হলো, তারপর main ও। incr1 আর incr2 গায়েব, তাই c1, c2, m1, m2 কেউ আর ধরে নেই। Garbage Collector পরে এগুলো heap থেকে সরিয়ে দিবে।