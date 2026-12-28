package main

import "fmt"

func produce(done <-chan struct{}) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := 1; ; n++ {
			select {
			case out <- n:
			case <-done:
				return
			}
		}
	}()
	return out
}

func main() {
	done := make(chan struct{})
	numbers := produce(done)

	for range 3 {
		fmt.Println(<-numbers)
	}
	close(done)
	for range numbers {
		// drain until the producer closes the channel
	}
	fmt.Println("producer stopped")
}
