package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup

	// (a) the send runs in its own goroutine, so main can receive
	ids := make(chan int)
	wg.Go(func() {
		ids <- 42
	})
	fmt.Println(<-ids)

	// (b) one sender, six values, the channel is not closed
	snapshot := []int{42, 7, 0, 18, 23, 51}
	ch := make(chan int)
	wg.Go(func() {
		for _, id := range snapshot {
			ch <- id
		}
	})
	for i := range len(snapshot) {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(<-ch)
	}
	fmt.Println()

	wg.Wait()
}
