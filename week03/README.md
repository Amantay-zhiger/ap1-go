# Week 3 - Concurrency in Go

## Runs

### go run -race .
~~~text
sequential: 325
channels: 325 <nil>
mutex: 325
all equal: true
~~~

### go run -race . -mode=racy
~~~text
WARNING: DATA RACE
Read at 0x00c0000cfe78 by goroutine 9:
  main.countRacy.func1()
      main.go:34
Previous write at 0x00c0000cfe78 by goroutine 8:
  main.countRacy.func1()
      main.go:34
racy: 325
Found 2 data race(s)
exit status 66
~~~

### go run . -mode=cancel
~~~text
counted before stop: true
error: context canceled
all workers exited: true
~~~

## Notes
Producer closes `jobs` after sending finishes (or on early return) because it is the only sender to `jobs`. A separate coordinator calls `wg.Wait()` and then closes `results` so workers never panic by sending to a closed channel. In `CountMutex`, `mu.Lock()` and `mu.Unlock()` protect only the shared `total` counter. Workers stop when `jobs` is closed and drained or immediately when `<-ctx.Done()` is selected.
