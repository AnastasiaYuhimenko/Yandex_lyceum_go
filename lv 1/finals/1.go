package main

import (
	"fmt"
)

func main() {
	const size = 5
	queue := make([]string, size)
	occupied := 0

	for {
		var first string
		if _, err := fmt.Scan(&first); err != nil {
			break
		}

		if first == "очередь" {
			for i := 0; i < size; i++ {
				if queue[i] == "" {
					fmt.Printf("%d. -\n", i+1)
				} else {
					fmt.Printf("%d. %s\n", i+1, queue[i])
				}
			}
			continue
		}

		if first == "количество" {
			fmt.Printf("Осталось свободных мест: %d\n", size-occupied)
			fmt.Printf("Всего человек в очереди: %d\n", occupied)
			continue
		}

		if first == "конец" {
			for i := 0; i < size; i++ {
				if queue[i] == "" {
					fmt.Printf("%d. -\n", i+1)
				} else {
					fmt.Printf("%d. %s\n", i+1, queue[i])
				}
			}
			break
		}

		var num int
		_, err := fmt.Scan(&num)
		if err != nil {
			fmt.Println("Запись на место невозможна: некорректный ввод")
			continue
		}

		if num < 1 || num > size {
			fmt.Printf("Запись на место номер %d невозможна: некорректный ввод\n", num)
			continue
		}

		if occupied == size {
			fmt.Printf("Запись на место номер %d невозможна: очередь переполнена\n", num)
			continue
		}

		if queue[num-1] != "" {
			fmt.Printf("Запись на место номер %d невозможна: место уже занято\n", num)
			continue
		}

		queue[num-1] = first
		occupied++
	}
}
