package main

import (
	"fmt"
	"sync"
)

func withMutex() int {
	var (
		wg sync.WaitGroup
		mu sync.Mutex
		n  int
	)
	for range 2 {
		wg.Go(func() {
			for range 10000 {
				mu.Lock()
				n++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return n
}

func withChannel() int {
	var wg sync.WaitGroup
	totals := make(chan int)
	for range 2 {
		wg.Go(func() {
			local := 0
			for range 10000 {
				local++
			}
			totals <- local
		})
	}

	n := 0
	for range 2 {
		n += <-totals
	}
	wg.Wait()
	return n
}

func main() {
	fmt.Println("mutex:", withMutex())
	fmt.Println("channel:", withChannel())
}
