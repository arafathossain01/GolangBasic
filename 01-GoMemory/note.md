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

<img src="./images/internal_memory_structure.png">