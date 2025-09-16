package main

import (
	"math/rand"
	"testing"
	"time"
)

func generateRandomData(n int) []int {
	rand.Seed(time.Now().UnixNano())
	data := make([]int, n)
	for i := range data {
		data[i] = rand.Intn(n * 10)
	}
	return data
}

func BenchmarkSelectionSort(b *testing.B) {
	data := generateRandomData(100_000)
	for i := 0; i < b.N; i++ {
		arr := make([]int, len(data))
		copy(arr, data)
		SelectionSort(arr)
	}
}

func BenchmarkQuickSort(b *testing.B) {
	data := generateRandomData(100_000)
	for i := 0; i < b.N; i++ {
		arr := make([]int, len(data))
		copy(arr, data)
		Quicksort(arr)
	}
}
