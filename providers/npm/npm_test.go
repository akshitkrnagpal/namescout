package npm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/akshitkrnagpal/namescout/scout"
)

func TestChecker(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/taken", "/-/org/taken/user", "/-/org/mixed/user":
			w.WriteHeader(http.StatusOK)
		case "/free", "/mixed", "/-/org/free/user":
			http.NotFound(w, r)
		default:
			w.WriteHeader(http.StatusTooManyRequests)
		}
	}))
	defer server.Close()

	checker := New(server.Client())
	checker.baseURL = server.URL

	tests := []struct {
		name          string
		packageStatus scout.Status
		orgStatus     scout.Status
		detail        string
	}{
		{name: "taken", packageStatus: scout.StatusTaken, orgStatus: scout.StatusTaken},
		{name: "free", packageStatus: scout.StatusFree, orgStatus: scout.StatusFree},
		{name: "mixed", packageStatus: scout.StatusFree, orgStatus: scout.StatusTaken},
		{name: "limited", packageStatus: scout.StatusUnknown, orgStatus: scout.StatusUnknown, detail: "HTTP 429"},
		{name: "UPPER", packageStatus: scout.StatusUnknown, orgStatus: scout.StatusUnknown, detail: "invalid npm name"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := checker.Check(context.Background(), tt.name)
			if len(got) != 2 || got[0].Target != "npm-pkg" || got[0].Status != tt.packageStatus || got[0].Detail != tt.detail {
				t.Fatalf("package Check() = %#v", got)
			}
			if got[1].Target != "npm-org" || got[1].Status != tt.orgStatus || got[1].Detail != tt.detail {
				t.Fatalf("organization Check() = %#v", got)
			}
		})
	}
}

func TestCheckerSelectedTarget(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/-/org/taken/user" {
			t.Errorf("unexpected path: %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	checker := New(server.Client(), TargetOrg)
	checker.baseURL = server.URL
	got := checker.Check(context.Background(), "taken")
	if len(got) != 1 || got[0].Target != "npm-org" || got[0].Status != scout.StatusTaken {
		t.Fatalf("Check() = %#v", got)
	}
}
