package scout

import (
	"context"
	"testing"
	"time"
)

type testChecker struct {
	delay  time.Duration
	target string
}

func (c testChecker) Check(context.Context, string) []Result {
	time.Sleep(c.delay)
	return []Result{{Target: c.target, Status: StatusFree}}
}

func TestRunPreservesCheckerOrder(t *testing.T) {
	results := Run(context.Background(), "name", []Checker{
		testChecker{delay: 20 * time.Millisecond, target: "first"},
		testChecker{target: "second"},
	})

	if len(results) != 2 || results[0].Target != "first" || results[1].Target != "second" {
		t.Fatalf("unexpected result order: %#v", results)
	}
}
