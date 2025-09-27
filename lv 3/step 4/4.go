package main

func CountingSort(contacts []string) map[string]int {
	res := make(map[string]int)

	for el := range contacts {
		res[contacts[el]] += 1
	}
	return res
}
