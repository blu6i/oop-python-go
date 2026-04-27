package service

import (
	"cmp"
	"slices"
)

// SortSlices — вспомогательная функция для сортировки слайсов любого типа.
// Она принимает слайс, функцию, извлекающую значение для сравнения, и направление.
func SortSlices[T any, V cmp.Ordered](data []T, keyFunc func(T) V, order string) {
	slices.SortFunc(data, func(a, b T) int {
		valA := keyFunc(a)
		valB := keyFunc(b)
		if order == "desc" {
			return cmp.Compare(valB, valA)
		}
		return cmp.Compare(valA, valB)
	})
}
