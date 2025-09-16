# 🚀 Sorting: Selection Sort vs Quicksort (in Go)

This project was created in Go to compare the performance of a simple O(n²) sorting algorithm (Selection Sort) with an optimized, recursive algorithm with an average complexity of O(n log n) (Quicksort).

The idea is inspired by Chapters 3 & 4 of the book *"Grokking Algorithms"* 📘 and demonstrates how a problem-solving strategy like "Divide and Conquer" can dramatically improve efficiency.

-----

## ⚙️ How to Run

Run the main program:

go run main.go

Run the benchmarks to compare speeds:

go test -bench=. -benchmem

-----

## 📊 Benchmark Results

On a dataset of 100,000 random items:

  * Selection Sort (O(n²)): \~4,000,000,000 ns/op 🐢
  * Quicksort (O(n log n)): \~53,000,000 ns/op 🚀

👉 Quicksort performed more than 75x faster than Selection Sort\!

-----

## 🧑‍💻 Author

Mahdi – Learning Go and sharing my algorithm projects\! - [https://www.linkedin.com/in/mahdi-shams/]
