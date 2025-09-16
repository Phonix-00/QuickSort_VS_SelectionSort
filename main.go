package main

import "fmt"

func SelectionSort(arr []int) []int {
	for i := 0; i < len(arr)-1; i++ {

		minIndex := i
		for j := i + 1; j < len(arr); j++ {
			if arr[j] < arr[minIndex] {
				minIndex = j
			}
		}
		arr[i], arr[minIndex] = arr[minIndex], arr[i]
	}

	return arr
}

func Quicksort(arr []int) []int {
	if len(arr) < 2 {

		return arr
	}

	pivotIndex := len(arr) / 2
	pivot := arr[pivotIndex]

	var less, greater []int
	for i, num := range arr {
		if i == pivotIndex {

			continue
		}
		if num <= pivot {
			less = append(less, num)
		} else {
			greater = append(greater, num)
		}
	}

	less = Quicksort(less)
	greater = Quicksort(greater)

	return append(append(less, pivot), greater...)
}

func main() {
	numbers := []int{64, 25, 12, 22, 11}
	fmt.Println("disorder slice:", numbers)

	SelectionSortOrder := SelectionSort(append([]int{}, numbers...))
	fmt.Println("order slice of SelectionSort:", SelectionSortOrder)

	QuickSortOrder := Quicksort(append([]int{}, numbers...))
	fmt.Println("order slice of QuickSort:", QuickSortOrder)
}
