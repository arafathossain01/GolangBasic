<p align="center" style="font-size:30px"><b>Chapter-06</b></p>

---

<p align="center" style="font-size:28px">GO Arrays</p>

Array হলো এমন একটি data structure, যেখানে একই ধরনের একাধিক data একটি নির্দিষ্ট ও ধারাবাহিক memory location এ পাশাপাশি সংরক্ষণ করা যায়, আর প্রতিটি element এর একটি করে index থাকে যা 0 থেকে শুরু হয়। Array এর size একবার ঠিক হলে আর বদলানো যায় না, এবং size টাইপেরই অংশ, তাই `[3]int` আর `[4]int` Go তে সম্পূর্ণ আলাদা type। Declare করার সময় মান না দিলে প্রতিটি index এ element এর type অনুযায়ী zero value বসে, যেমন `int` এ **0**, `string` এ খালি string **""**, `bool` এ **false** আর `pointer` এ **nil**। Index এর সীমা `0` থেকে `len-1` পর্যন্ত, বাইরে গেলে constant index এ compile error আর variable index এ runtime এ panic হয়। Element গুলো পাশাপাশি memory তে থাকে বলে index দিয়ে যেকোনো element এ সরাসরি ও খুব দ্রুত (O(1)) পৌঁছানো যায়। 
> **Array একটি value type, তাই এক variable থেকে আরেক variable এ assign করলে বা function এ পাঠালে পুরো array copy হয় এবং original array বদলায় না, বদলাতে চাইলে pointer পাঠাতে হয়।**