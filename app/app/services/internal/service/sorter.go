package service

import (
	"cmp"
	"slices"
)

// SortSlices - универсальная функция для сортировки слайсов любого типа.
// Принимает данные, селектор поля для сравнения и направление сортировки (asc/desc).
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
