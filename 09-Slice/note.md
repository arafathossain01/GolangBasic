<p align="center" style="font-size:30px"><b>Chapter-08</b></p>

---

<p align="center" style="font-size:28px">GO Slice</p>

Go-তে slice হলো কোনো array-এর কিছু element নিয়ে কাজ করার একটি flexible way। কিন্তু slice নিজে সাধারণত সেই element-গুলোর নতুন copy বানিয়ে রাখে না। বরং slice **underlying array**-এর কিছু অংশকে দেখায়/access করে।  
Slice ৩ টা জিনিস ধরে রাখেঃ
- Pointer
- Length
- Capacity 

**Pointer:** underlying (মূল) array এর যেখান থেকে slice শুরু হয়েছে ওই index এর memory address রাখে।

**Length:** slice এ কয়টি উপাদান আছে ওই সংখ্যা। 

**Capacity:** স্লাইসের শুরুর উপাদান থেকে **মূল অ্যারের শেষ উপাদান পর্যন্ত** মোট কয়টি উপাদান আছে। 

Slice এর বৈশিষ্ট্যঃ 
1. অ্যারের সাইজ আগে থেকেই নির্দিষ্ট থাকে এবং পরিবর্তন করা যায় না, কিন্তু স্লাইসের সাইজ রানটাইমে পরিবর্তন করা সম্ভব। 
2. একটি স্লাইস পর্দার অন্তরালে একটি মূল অ্যারের ওপর ভিত্তি করে তৈরি হয় এবং তার ডেটা রেফারেন্স বা নির্দেশ করে। 

Slice বানাইতে পারি 6 ভাবে। 
1. array থেকে slice
2. slice থেকে slice
3. make function use করে slice (type, size)
4. make function use করে slice (type, size, capacity)
5. slice literal 
6. empty slice

যখন empty slice বানাই তখন **append()** function use করে slice এ value insert করা লাগে। append() function **slice এর শেষ এ new value insert করে।** 

Empty slice এর জন্য memory তে একটা জায়গা দখল করে। সেখানে **pointer হিসাবে nil** রাখে এবং **length and capacity 0** রাখে। যখন append() দিয়ে নতুন value insert করা হয় তখন একটা আলাদা array বানায় go এবং ওই array এর pointer, length, capacity এর জন্য নিজে নিজে একটা slice বানায়ে ওই slice টা empty array এর সাথে connect করে দেয় পরে আমরা pointer, length, capacity use করে append করা array এর information দেখতে পাই। 

Append করার সময় যদি length সমান হয়ে যায় capacity এর তাহলে capacity কে তার আগের capacity এর দুইগুন বানায়ে value insert করবে। যখন length এর সাইজ 1024 এর বেশি হয়ে যাবে তখন আর দুইগুন বারবে নাহ ২৫% করে underlying increase হয়। 

> **Variadic function:** এই function এ আমরা ইচ্ছামতো argument pass করতে পারবো, যেই variable argument গুলাকে receive করবে সেইটা একটা slice হবে। 

