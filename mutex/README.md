# Understanding Go's `sync.Mutex` Under the Hood

A practical walkthrough of how `sync.Mutex` works in Go: the critical section problem, the lock state machine, spinning, the semaphore wait queue, and normal vs. starvation mode.

---

## Table of Contents

1. [The problem: critical sections and race conditions](#1-the-problem-critical-sections-and-race-conditions)
2. [Mutex anatomy](#2-mutex-anatomy)
3. [Lock: the fast path and slow path](#3-lock-the-fast-path-and-slow-path)
4. [Unlock](#4-unlock)
5. [Normal mode vs. starvation mode](#5-normal-mode-vs-starvation-mode)
6. [Who does what: CPU, mutex, runtime](#6-who-does-what-cpu-mutex-runtime)
7. [Common misconceptions](#7-common-misconceptions)
8. [Practical usage tips](#8-practical-usage-tips)

---

## 1. The problem: critical sections and race conditions

A **critical section** is a region of code that touches shared data and must be executed by only one goroutine at a time. Without protection, concurrent goroutines can interleave their reads and writes and corrupt state (a **data race**).

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	var (
		mu      sync.Mutex
		counter int
		wg      sync.WaitGroup
	)

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()         // enter critical section
			counter++         // shared data
			mu.Unlock()       // leave critical section
		}()
	}

	wg.Wait()
	fmt.Println(counter) // always 1000
}
```

Remove the `Lock`/`Unlock` pair and `counter++` (a read-modify-write) will lose updates. Run `go run -race .` to see the race detector flag it.

`sync.Mutex` provides **mutual exclusion** at the software level, built on top of a hardware atomic instruction and the Go runtime's goroutine parking mechanism.

---

## 2. Mutex anatomy

`sync.Mutex` is a small struct, not just a boolean:

```go
type Mutex struct {
	state int32  // bitfield: lock flag, woken flag, starving flag, waiter count
	sema  uint32 // semaphore used to park and wake goroutines
}
```

The `state` field packs several pieces of information:

| Bits | Name | Meaning |
|------|------|---------|
| bit 0 | `mutexLocked` | The mutex is currently held |
| bit 1 | `mutexWoken` | A goroutine has been woken or is spinning, so `Unlock` need not wake another |
| bit 2 | `mutexStarving` | The mutex is in starvation mode |
| bits 3+ | waiter count | Number of goroutines blocked on the semaphore |

So "locked / unlocked" is just one bit. A zero-value mutex (`state == 0`) is unlocked with no waiters.

---

## 3. Lock: the fast path and slow path

### Fast path

```go
func (m *Mutex) Lock() {
	if atomic.CompareAndSwapInt32(&m.state, 0, mutexLocked) {
		return // uncontended: one atomic instruction, inlined
	}
	m.lockSlow()
}
```

**Compare-And-Swap (CAS)** is an atomic CPU instruction (e.g. `LOCK CMPXCHG` on x86): "if the value is currently `0`, set it to `1`, and tell me whether it worked." Exactly one goroutine can win that race. When there is no contention, this is the entire cost of `Lock`.

### Slow path (`lockSlow`)

If the CAS fails, the mutex is contended. The goroutine then loops:

1. **Spin (briefly) if allowed.** Spinning means busy-waiting on the CPU hoping the holder releases soon, which avoids the cost of sleeping and waking. Spinning is bounded and conditional:
   - limited to a few rounds (about 4 iterations of ~30 `PAUSE` instructions each), not a time budget
   - only on a multicore machine with `GOMAXPROCS > 1`
   - only if at least one other `P` is running
   - only if the current `P`'s local run queue is empty
   - never in starvation mode
2. **Compute the desired new state** (set the waiter count, the woken flag, the starving flag, and so on) and try to install it with CAS.
3. **If the CAS succeeded and the lock bit was clear**, the goroutine now owns the lock and returns.
4. **Otherwise, park.** The goroutine registers as a waiter and sleeps on the mutex's semaphore (`runtime_SemacquireMutex`). A sleeping goroutine consumes no CPU.

```mermaid
flowchart TD
    A[Lock called] --> B{CAS state 0 to locked}
    B -- success --> Z[Own the lock]
    B -- fail --> C{Can spin?}
    C -- yes --> D[Spin, retry]
    D --> B
    C -- no --> E[Update state: waiter count, flags]
    E --> F{Lock acquired by CAS?}
    F -- yes --> Z
    F -- no --> G[Park on semaphore]
    G --> H[Woken by Unlock]
    H --> B
```

### Where do the "queues" live?

- **Waiters blocked on the mutex** sit in a **semaphore wait queue** managed by the runtime (`semaRoot`, a hash table keyed by the address of the mutex's `sema` word). New waiters join the back (FIFO). A goroutine that was already woken once and lost the race is re-queued at the **front** (LIFO) so it is not penalized twice.
- **Goroutines that are runnable** (including one just woken) sit in the scheduler's **run queues** (one local queue per `P`, plus a global queue). A spinning goroutine is simply executing on a thread; it is not in any mutex-specific queue.

---

## 4. Unlock

```go
func (m *Mutex) Unlock() {
	new := atomic.AddInt32(&m.state, -mutexLocked) // clear the lock bit
	if new != 0 {
		m.unlockSlow(new)
	}
}
```

- If there are no waiters, `Unlock` is a single atomic operation and returns.
- If there are waiters, `unlockSlow` wakes one via `runtime_Semrelease`. That dequeues a goroutine from the semaphore queue and marks it **runnable** (`goready`), placing it on a run queue.
- Unlocking an already-unlocked mutex is a **fatal error** (`sync: unlock of unlocked mutex`), not a recoverable panic.
- A mutex is **not owned by a goroutine**: one goroutine may lock and another unlock. This is legal but rarely a good idea.

Important: **the runtime scheduler does not watch the mutex.** There is no loop checking `state == 0`. Waking is event-driven and triggered by `Unlock` itself.

---

## 5. Normal mode vs. starvation mode

This is the key design trade-off between throughput and fairness.

### Normal mode (default)

- Waiters queue in FIFO order.
- A woken waiter does **not** receive the lock; it must **compete** with newly arriving goroutines that are already running on a CPU.
- New arrivals often win (they are already hot on-core), which gives high throughput but can leave an unlucky waiter waiting a long time.

### Starvation mode

- Triggered when a waiter fails to acquire the lock for more than **1 ms**.
- `Unlock` hands ownership **directly** to the waiter at the front of the queue.
- New arrivals do not spin and do not try to grab the lock; they join the tail of the queue.
- The mutex returns to normal mode when a waiter acquires it and either it is the last waiter in the queue or it waited less than 1 ms.

```mermaid
stateDiagram-v2
    [*] --> Normal
    Normal --> Starvation: a waiter fails to get the lock for over 1 ms
    Starvation --> Normal: last waiter, or waited under 1 ms
```

---

## 6. Who does what: CPU, mutex, runtime

| Component | Responsibility |
|-----------|----------------|
| **CPU** | Provides the atomic instructions (CAS, atomic add) that make state changes indivisible. It has no notion of spinning policy or goroutines. |
| **`sync.Mutex` code** | Decides when to take the fast path, spin, update flags, enter or leave starvation mode, and when to park or wake (`lockSlow`, `unlockSlow`). |
| **Go runtime (semaphores + scheduler)** | Parks a goroutine off its thread and queues it (`semacquire`), and on `semrelease` dequeues one and makes it runnable. The scheduler only runs what has been made runnable. |

---

## 7. Common misconceptions

| Misconception | Reality |
|---------------|---------|
| The mutex is a 0/1 flag | It is a bitfield (locked, woken, starving, waiter count) plus a semaphore |
| There is a "running queue" and "waiting queue" owned by the mutex | Waiters live in a runtime **semaphore queue**; runnable goroutines live in the scheduler's **run queues** |
| The scheduler monitors the mutex state and schedules goroutines when it becomes 0 | `Unlock` wakes a waiter through the semaphore; the scheduler is not polling |
| A woken goroutine automatically gets the lock | In normal mode it must compete again; only in starvation mode is the lock handed off directly |
| Spinning lasts for some amount of time | It is a small, fixed number of iterations, and only under favorable conditions |
| The CPU decides to spin | The CPU only executes atomics; spinning policy is software in `lockSlow` |

---

## 8. Practical usage tips

- **Always pair `Lock` with `defer Unlock`** so early returns and panics release the lock:
  ```go
  mu.Lock()
  defer mu.Unlock()
  ```
- **Keep critical sections small.** Do not hold a mutex across I/O, network calls, or channel operations.
- **Never copy a mutex** after first use (including by passing a struct containing it by value). `go vet` catches this (`copylocks`).
- **Mutexes are not reentrant.** Locking twice from the same goroutine deadlocks.
- **Read-heavy workload?** Consider `sync.RWMutex`, which allows many concurrent readers or one writer.
- **Simple counters?** `sync/atomic` can be cheaper than a mutex.
- **Detect problems early:** `go test -race ./...` and `go vet ./...`.

---
