<p align="center" style="font-size:30px"><b>Chapter-07</b></p>

---

<p align="center" style="font-size:28px">GO Pointers</p>

Pointer হলো এমন একটি variable, যেটি সরাসরি কোনো value store না করে অন্য একটি variable-এর memory address store করে। অর্থাৎ pointer-এর মাধ্যমে আমরা কোনো variable কোথায় memory-তে রাখা আছে সেই address জানতে এবং সেই address ব্যবহার করে মূল variable-এর value access বা পরিবর্তন করতে পারি। 

যখন একটা বড় size এর array কে অন্য একটা function এ pass করবো তখন সেই array এর value গুলা একটা একটা করে copy হয়ে তারপর যাবে। এই copy করতে অনেক সময় নিবে বড় size এর জন্য তখন system slow হয়ে যাবে। তাই array কে সরাসরি pass না করে তার address টা pass করে দিলে এই slow হবে নাহ। এই কাজ করার জন্য আমাদের pointer এর দরকার হয়। 

**Pass by value:** Pass by value মানে হলো function-এ variable-এর value-এর একটি copy পাঠানো হয়। তাই function-এর ভিতরে parameter-এর value পরিবর্তন করলেও সাধারণত **original variable পরিবর্তন হয় না।** 

**Pass by reference:** Pass by reference মানে function-কে এমনভাবে variable-এর reference/address দেওয়া হয় যাতে function-এর ভিতর থেকে original variable-কে **directly access বা modify করা যায়।** 
