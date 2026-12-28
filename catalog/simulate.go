package catalog

import "sync"

// Outcome is the result of one borrow attempt.
type Outcome struct {
	Member string
	BookID int
	Err    error
}

// Simulate lets every member try to borrow every ID at the same time.
// Member k starts at position k and wraps around.
func Simulate(reg *Registry, members []string, ids []int) []Outcome {
	ch := make(chan Outcome)

	var wg sync.WaitGroup
	for k, member := range members {
		wg.Go(func() {
			for i := range ids {
				id := ids[(k+i)%len(ids)]
				ch <- Outcome{Member: member, BookID: id, Err: reg.Borrow(id, member)}
			}
		})
	}

	// The coordinator closes the channel after all members finish.
	go func() {
		wg.Wait()
		close(ch)
	}()

	var outcomes []Outcome
	for o := range ch {
		outcomes = append(outcomes, o)
	}
	return outcomes
}

// Summary counts the outcomes of a simulation.
type Summary struct {
	Borrowed  int            // attempts that succeeded
	Rejected  int            // attempts that failed
	PerMember map[string]int // successful borrows per member
}

// Summarize builds a Summary from the outcomes.
func Summarize(outcomes []Outcome) Summary {
	s := Summary{PerMember: make(map[string]int)}
	for _, o := range outcomes {
		if o.Err != nil {
			s.Rejected++
			continue
		}
		s.Borrowed++
		s.PerMember[o.Member]++
	}
	return s
}
