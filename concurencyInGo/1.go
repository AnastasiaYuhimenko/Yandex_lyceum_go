package main

import (
	"fmt"
	"sync"
)

func main() {
	wg := sync.WaitGroup{} // создаем waitgroup
	counter := 20
	for i := 0; i < counter; i++ {
		wg.Add(1)         // добавляем в счетчик waitgroup 1(количество выполняемых горутин)
		go func(in int) { // переопределяем переменную, чтобы вывод был корректным
			defer wg.Done() // через deffer по завершению выполнения горутины -1 из счетчика
			fmt.Println(in * in)
		}(i)

	}
	wg.Wait() // ждем пока счетчик не станет равном 0
}
