<p align="center" style="font-size:30px"><b>Chapter-09</b></p>

---

<p align="center" style="font-size:30px">Computer Architecture and Basic Operating System</p>

**Computer Architecture** -> Hardware কী কী আছে এবং কীভাবে কাজ করে

**Operating System (OS)** -> সেই hardware-কে কে, কীভাবে ম্যানেজ করে

---

<h3>Computer History</h3>

<p>Computer একটি গণনাকারী যন্ত্র, খ্রিষ্টপূর্ব প্রায় ২৪০০-৩০০০ অব্দে মানব ইতিহাসের প্রথম গণনাকারী যন্ত্র <b>অ্যাবাকাস</b> আবিষ্কার করা হয়। যোগ, বিয়োগ, গুণ ও ভাগের মতো পাটিগণিতীয় হিসাবের কাজ দ্রুত করার জন্য এটি তৈরি করা হয়েছিল।</p>

<p><a href="https://en.wikipedia.org/wiki/Gottfried_Wilhelm_Leibniz"><b>গটফ্রিড ভিলহেল্ম লাইবনিজ</b></a> একজন বিখ্যাত জার্মান দার্শনিক এবং গণিতবিদ। আধুনিক কম্পিউটার বিজ্ঞানের ভিত্তি হিসেবে পরিচিত বাইনারি সংখ্যা পদ্ধতি তিনি আবিষ্কার করেন।</p>

<p>১৮৩৭ সালে মানব ইতিহাসে প্রথম <b>মেকানিক্যাল কম্পিউটার</b> নিয়ে আসেন  <a href="https://bn.wikipedia.org/wiki/%E0%A6%9A%E0%A6%BE%E0%A6%B0%E0%A7%8D%E0%A6%B2%E0%A6%B8_%E0%A6%AC%E0%A7%8D%E0%A6%AF%E0%A6%BE%E0%A6%AC%E0%A7%87%E0%A6%9C"><b>চার্লস ব্যাবেজ</b></a>। মেকানিক্যাল কম্পিউটার হলো এমন এক ধরনের কম্পিউটার যা কোনো ইলেকট্রনিক্স বা বিদ্যুৎ ছাড়াই সম্পূর্ণ যান্ত্রিক পার্টস দিয়ে তৈরি হতো। এই কম্পিউটারগুলোকে নির্দেশ বা প্রোগ্রাম দেওয়ার জন্য ছিদ্রযুক্ত কাগজ বা পাঞ্চড কার্ড ব্যবহার করা হতো।</p>

<p>১৮৪৩ সালে বিখ্যাত গণিতবিদ চার্লস ব্যাবেজের <b>'অ্যানালিটিক্যাল ইঞ্জিন'</b> জন্য একটি অ্যালগরিদম তৈরি করেছিলেন <b>অ্যাডা লাভলেস</b>। এই অ্যালগরিদমটিই ছিল ইতিহাসের প্রথম কম্পিউটার প্রোগ্রাম, যার কারণে তাঁকে পৃথিবীর প্রথম কম্পিউটার প্রোগ্রামার হিসেবে স্বীকৃতি দেওয়া হয়।</p>

<p>১৯৪৫ সালে ভ্যাকিউম টিউব ব্যবহারের মাধ্যমে <a href="https://www.computerhistory.org/timeline/computers/"><b>ENIAC</b></a> নামের প্রথম ইলেকট্রনিক কম্পিউটার আবিষ্কার করা হয়। যেটা ১ সেকেন্ডে ৫০০০ যোগ বা বিয়োগ করতে পারতো। এরপর Quantum physics দিয়ে transistor ব্যবহার করে ১৯৫৫ সালের দিকে <a href="https://www.intel.com/content/www/us/en/newsroom/tech101/the-transistor-explained.html"><b>transistor computer</b></a> ব্যবহার করা শুরু হয়। এই computer আর ছোট ছিল।  এরপর ১৯৫৯ এর দিকে Integrated Circuit (IC) দিয়ে অনেক transistor কে ছোট chip এ নিয়ে আসা হয়। এরপর ১৯৭১ সালে <b>intel 4004 model</b> এর microprocessor বের করেন যেটা ছিল <b>৪ বিট computer</b>.এরপর Apple ১৯৭৬ সালে Apple 1 নামের একটা জনপ্রিয় ব্যক্তিগত কম্পিউটার নিয়ে আসে. </p>

---
<p align="center" style="font-size:30px">Computer Architecture</p>

<h3>Computer Basic Component</h3>

- **CPU** - instruction execute করে এবং calculation করে।
- **Memory (RAM)** - বর্তমানে চলমান program ও data সাময়িকভাবে রাখে। 
- **Storage** - data/program দীর্ঘ সময়ের জন্য রাখে, যেমন SSD/HDD। 
- **Input Devices** - computer-এ data দেয়, যেমন keyboard, mouse।
- **Output Devices** - computer-এর result দেখায়/দেয়, যেমন monitor, speaker। 
- **I/O Devices** - Input এবং Output দুটো কাজেই ব্যবহার হতে পারে। 
- **Motherboard** - বিভিন্ন hardware component-কে connect করে। 

<h3 align="center">CPU (Central Processing Unit)</h3>

CPU হলো computer-এর প্রধান processing unit, যেটা program-এর instruction execute করে।

CPU এর প্রধান অংশঃ

- **ALU (Arithmetic Logic Unit):** এটা মূলত arithmetic এবং logical operation করে।
- **Control Unit:** এর কাজ হলো CPU-এর কোন অংশ কখন কী করবে তা ঠিক করে দেয়।
- **Registers:** Register হলো CPU-এর ভিতরের **খুব দ্রুত এবং ছোট** storage। CPU যখন কোনো data নিয়ে কাজ করছে, তখন সেই data/instruction-এর প্রয়োজনীয় অংশ register-এ রাখা হয়।
 
<div>
<img src="./images/CPU.png">
<p align="center"><em>Central Processing Unit</em></p>
</div>

<h3 align="center">Memory</h3>

Computer memory হল এমন জায়গা যেখানে CPU এর প্রয়োজন মতো data ও instruction সাময়িক ভাবে রাখা হয়। সাধারণত এই কাজ করে থাকে RAM. RAM কে volatile memory বলে, কারন power বন্ধ হয়ে গেলে RAM এর ডাটা হারিয়ে যায়। RAM হলো CPU-এর **working area**। RAM অনেক fast, **RAM (Random Access Memory)** এত ফাস্ট হওয়ার প্রধান কারণ হলো এর ডিজাইন, ইলেকট্রনিক গঠন এবং প্রসেসরের সাথে এর সরাসরি যোগাযোগ ব্যবস্থা। এটি সরাসরি ট্রানজিস্টর ও ক্যাপাসিটরের মাধ্যমে বৈদ্যুতিক সংকেতে কাজ করে। এতে কোনো যান্ত্রিক বা জটিল ডেটা প্রসেসিং ব্লকের প্রয়োজন হয় না।

<div>
<img src="./images/RAM.png">
<p align="center"><em>Random Access Memory</em></p>
</div>

<h3 align="center">Storage</h3>

Storage এমন জায়গা যেখানে আমরা program ও data কে দীর্ঘ সময় ধরে সংরক্ষণ করতে পারি। যেমনঃ SSD, HDD. এসএসডি **ন্যান্ড ফ্ল্যাশ (NAND Flash)** মেমরি দিয়ে তৈরি। এতে ডেটা সংরক্ষণ করতে হলে পুরো ব্লক মুছে তারপর নতুন ডেটা লিখতে হয়, যা র‍্যামের তুলনায় অনেক বেশি সময় নেয়। 

<h3 align="center">Register and N-bit Computer</h3>

N-bit computer মানে CPU-এর প্রধান register-এর ধারণক্ষমতা N বিট। CPU একবারে সর্বোচ্চ N বিট data ধরে রাখতে ও প্রসেস করতে পারে।

<div>
<img src="./images/Register Set.png">
<p align="center"><em>Register Set</em></p>
</div>

যদি computer 8-bit এর হয় তার মানে হলো ওই কম্পিউটারের প্রসেসরের ভেতরের মূল রেজিস্টারগুলোর ধারণক্ষমতা ৮ বিট। প্রতিটি রেজিস্টার একবারে সর্বোচ্চ ৮ বিট (বা ১ বাইট) ডেটা নিজের কাছে ধরে রাখতে পারে এবং প্রসেস করতে পারে। ৮ বিটের একটি রেজিস্টার একসাথে ০ থেকে ২৫৫ (2^8-1) পর্যন্ত যেকোনো একটি পূর্ণসংখ্যা ধরে রাখতে পারে। প্রসেসরটি তার মেমোরি বা র‍্যাম (RAM) থেকে একবারে কেবল ৮ বিট ডেটা আদান-প্রদান করতে পারে।

১৬-বিট (16-bit) কম্পিউটার মানে হলো ওই কম্পিউটারের প্রসেসরের প্রধান রেজিস্টারগুলোর ধারণক্ষমতা ১৬ বিট。 অর্থাৎ, এর সিপিইউ (CPU) একবারে বা একটি নির্দিষ্ট ক্লক সাইকেলে সর্বোচ্চ ১৬-বিট ডাটা প্রসেস বা নাড়াচাড়া করতে পারে। ১৬ বিট দিয়ে বাইনারিতে সর্বোচ্চ 2¹⁶ = 65,536 টি ভিন্ন মান বা সংখ্যা (০ থেকে ৬৫,৫৩৫ পর্যন্ত) সরাসরি প্রকাশ করা যায়।

৩২-বিট (32-bit) কম্পিউটার মানে হলো ওই কম্পিউটারের প্রসেসরের প্রধান রেজিস্টারগুলোর ধারণক্ষমতা ৩২ বিট। অর্থাৎ, এর সিপিইউ (CPU) একবারে বা একটি নির্দিষ্ট ক্লক সাইকেলে সর্বোচ্চ ৩২টি বাইনারি ডিজিট প্রসেস করতে পারে। 

৬৪-বিট (64-bit) কম্পিউটার মানে হলো ওই কম্পিউটারের প্রসেসরের প্রধান রেজিস্টারগুলোর ধারণক্ষমতা ৬৪ বিট। আজকের দিনে আমরা যে স্মার্টফোন, ল্যাপটপ বা ডেস্কটপ কম্পিউটার ব্যবহার করি, তার প্রায় সবগুলোই এই ৬৪-বিট প্রযুক্তির। প্রসেসর একবারে বা এক ক্লক সাইকেলে ৬৪টি বাইনারি ডিজিট প্রসেস করতে পারে। 

Register set এর ভিতরে দুই ধরনের register থাকে। 
1. special purpose register
2. general purpose register

**Special Purpose Register**

এই রেজিস্টারগুলো প্রসেসরের নিজস্ব "**ম্যানেজার বা ট্রাফিক পুলিশ**"। এদের কাজ আগে থেকেই প্রসেসরের হার্ডওয়্যারে ফিক্সড বা নির্ধারিত করা থাকে। প্রসেসর যেন সঠিকভাবে এবং নিখুঁতভাবে চলতে পারে, তা নিয়ন্ত্রণ করাই এদের মূল কাজ।

**Program Counter (PC):** প্রসেসর লাইনে দাঁড়িয়ে থাকা ইনস্ট্রাকশনগুলোর মধ্যে বর্তমানে যে কাজটি করছে, তার ঠিক পরের কাজটি মেমোরির কোন ঠিকানায় আছে, তা (Program Counter) মনে রাখে। 

**Instruction Register (IR):** র‍্যাম থেকে যে কমান্ডটি মাত্র তুলে আনা হলো, তা প্রসেসর বুঝে ওঠার আগ পর্যন্ত (Instruction Register) সাময়িকভাবে ধরে রাখে।

**Stack কী?**

Function call চললে তার সব তথ্য (variable, return address ইত্যাদি) RAM-এর একটা বিশেষ অংশ Stack-এ রাখা হয়। এটা থালার স্তূপের মতো: শেষে রাখা থালা আগে তোলা হয় (LIFO)।

**Stack Pointer (SP):** Stack সাধারণত বড় address থেকে ছোট address-এর দিকে বাড়ে. 
- Push করলে → SP-এর মান কমে (বামে সরে)
- Pop করলে → SP-এর মান বাড়ে (ডানে সরে)

**Base Pointer (BP):** একটা নির্দিষ্ট function call-এর জন্য স্ট্যাক ফ্রেমের একটা fixed reference point ধরে রাখে। 

--- 

<h3 align="center">Stack Pointer and Base Pointer Works</h3>

<div>
<img src="./images/ram_memory_layout_1.png">
<p align="center"><em>SP and BP</em></p>
</div>

SP stack এর একদম top address কে point করে রাখে (132). যখন function এ value push হয় SP ধিরে ধিরে কমতে থাকে(বামে সরে আসে), একটা করে value stack এ push হলেই stack সামনে আগাইতে থাকে আর SP current address কে পয়েন্ট করতে থাকে এবং register set এ থাকা SP update হইতে থাকে। যখন stack থেকে value pop হতে থাকে তখন SP এর মান বাড়তে থাকে (ডানে সরে যায়)। BP initially প্রথম SP কে point কইরা রাখে কিন্তু নতুন function stack এ না আসা পর্যন্ত BP update হয় নাহ। যখন নতুন function stack এ push হয় তখন BP ওই নতুন function এর একটা ঘর এ আগের BP এর address নিয়ে রাখে।

<div>
<img src="./images/ram_memory_layout_2.png">
<p align="center"><em>SP and BP</em></p>
</div>

যখন function এর কাজ শেষ হয়ে যায় তখন stack থেকে function এর value গুলা ধিরে ধিরে pop হতে থাকে একটা সময় পুরা function তাই pop হয়ে যায় এবং BP আগের address দিয়ে আগের function এ নিয়ে যেতে সাহায্য করে porgram কে। যখন program আগের জায়গায় যায় তখন BP old BP এর address টাতে ফিরে যাবে এবং register set এর BP register update হয়ে old address টা রাখবে। যখন কোন value খুজা লাগে তখন BP এর address ওই value বা variable এর address এর সাথে বারিয়ে কমিয়ে value খুঁজে বের করে। return address এর কাজ হোলো function শেষ হলে কোথায় যাবে program সেইটা point করে রাখা। এভাবে SP BP কাজ করে।  

---

<h3 align="center"> CPU working process </h3>

<div>
<img src="./images/cpu_memory_flow.png">
<p align="center"><em>CPU Working Process</em></p>
</div>

CPU-এর ভিতরে থাকা **Program Counter (PC)** register পরবর্তী যে instruction execute করতে হবে, সেই instruction-এর memory address ধরে রাখে। PC-এর address অনুযায়ী CPU RAM থেকে সেই instruction fetch করে। Fetch করা instruction CPU-এর Instruction Register (IR)-এ রাখা হয়। এরপর Control Unit IR-এর instruction দেখে বুঝে নেয় কী operation করতে হবে এবং CPU-এর বিভিন্ন অংশকে প্রয়োজনীয় control signal দেয়। যদি arithmetic বা logical operation হয়, তাহলে প্রয়োজনীয় data register-এ নিয়ে ALU সেই operation করে। ALU-এর result আবার কোনো CPU register-এ রাখা হয়, অথবা প্রয়োজন অনুযায়ী memory-তে store করা হয়। এরপর PC পরবর্তী instruction-এর address দেয় এবং আবার একই Fetch → Decode → Execute cycle চলতে থাকে। 

---

<p align="center" style="font-size:30px">Fundamental of Operating System</p>