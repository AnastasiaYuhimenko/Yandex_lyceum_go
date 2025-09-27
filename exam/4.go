package main

type Pred[T any] func(T) bool

func Filter[T any](in <-chan T, pred Pred[T]) <-chan T {
	out := make(chan T)
	go func() {
		for i := range in {
			if pred(i) {
				out <- i
			}
		}
		close(out)

	}()
	return out
}
