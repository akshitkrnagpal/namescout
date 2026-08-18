// Package scout contains the provider contract and the concurrent check runner.
package scout

import (
	"context"
	"sync"
)

// Status is the outcome of an availability check.
type Status string

const (
	StatusFree    Status = "free"
	StatusTaken   Status = "taken"
	StatusUnknown Status = "unknown"
)

// Result is one row in the namescout output.
type Result struct {
	Target string
	Status Status
	Detail string
}

// Checker is implemented by every availability provider.
//
// A checker may return more than one result. The domain checker, for example,
// returns one result per TLD.
type Checker interface {
	Check(ctx context.Context, name string) []Result
}

// Run executes checkers concurrently and preserves their registration order.
func Run(ctx context.Context, name string, checkers []Checker) []Result {
	results := make([][]Result, len(checkers))

	var wg sync.WaitGroup
	wg.Add(len(checkers))
	for i, checker := range checkers {
		go func() {
			defer wg.Done()
			results[i] = checker.Check(ctx, name)
		}()
	}
	wg.Wait()

	var flattened []Result
	for _, group := range results {
		flattened = append(flattened, group...)
	}
	return flattened
}
