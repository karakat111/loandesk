# Loan Desk

Assignment 2, concurrency part. Utembayeva Karakat, SE-2535.

## How to run

You need Go 1.26 or newer.

    go run -race ./exercises/a1        # same for a2 ... a6
    go run ./cmd/loandesk              # flags: -file, -workers, -members
    go test -race -count=10 ./...

## Output of go run ./cmd/loandesk

    Loaded 12 books from books.csv
    Records 12
    Sequential 7
    Channel 7
    Mutex 7
    Every ID seen once: true
    Cancelled run stopped
    Members 3 tried 12 books each
    Borrowed 7, rejected 29
    Available after simulation 0
    Available after returns 7

## Part A

**A1. Why is there no data race without a mutex?**
Each goroutine writes only its own element fees[i], so no two goroutines touch the same memory.
main reads the slice only after wg.Wait(), when all writes are done.

**A2. Why is the order of the six IDs guaranteed?**
One goroutine sends them one by one and main is the only receiver, so they arrive in the order they were sent.
With two workers, both send results on their own schedule, and the scheduler decides who goes first.

**A3. What happens if ids <- 0 moves above the receive?**
The program deadlocks: the buffer already holds two values, so the third send blocks,
and the only code that could receive is main, which is the one blocked.

    fatal error: all goroutines are asleep - deadlock!

**A4. What does the id == 0 version print?**
It prints only 42 and 7. ID 0 is a real book here, so the loop stops too early, loses 0, 18, 23 and 51,
and leaves the sender blocked forever.

**A5. Why can the producer send one more number, and why drain?**
After close(done) the producer may be in a select where both the send and done are ready (main is already
receiving again), and select picks one at random. Draining until the channel is closed proves that the
producer goroutine has returned, so "producer stopped" is true.

**A6. The unsafe counter**

First lines of the race report from go run -race:

    ==================
    WARNING: DATA RACE
    Read at 0x00c000018108 by goroutine 9:

n++ is three steps: read, add, write. Worker 1 reads 5, worker 2 reads 5, worker 1 writes 6,
worker 2 writes 6. Two increments happened but the counter grew by one. Getting 20000 once only means
the bad order did not show up in that run.

## Part C: design answers

**1. Who closes jobs, results and outcomes?**
feed closes jobs because it is the only sender. The coordinator goroutine in Run closes results after
wg.Wait(), and the coordinator in Simulate closes the outcomes channel the same way. A worker cannot close
results because other workers may still be sending, and sending on a closed channel panics. A second close
panics too.

**2. What if only the producer checked done?**
The producer would stop and close jobs, but a worker blocked on results <- r would stay blocked if nobody
reads. wg.Wait() would never return, results would never be closed, and the goroutines would leak.

**3. Why is the count of the cancelled run never printed?**
It is partial. How many books were processed before the cancel depends on scheduling, so the number can
differ between runs and does not describe the catalog.

**4. What does the mutex in Registry protect?**
The loans map (book ID to holder). The check and the update must happen under one lock, otherwise two
members could both see the book as free and both take it, and the second write would overwrite the first.

**5. Change ID 7 from 30 loan days to 0**
Sequential, Channel and Mutex become 8. The simulation prints "Borrowed 8, rejected 28",
"Available after simulation 0" and "Available after returns 8". "Records 12" and "Members 3 tried 12 books
each" stay the same. Output is identical with 1 and 8 workers. Inside the program, 8 workers take jobs and
send results in an order that can change from run to run, and WithMutex splits the indices differently
(with 8 workers, workers 0 to 3 check two books each and the rest check one). Which member gets which book
can also differ between runs.

The command test expects the original books.csv, so restore the file after this experiment.
