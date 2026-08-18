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
		case "/taken":
			w.WriteHeader(http.StatusOK)
		case "/free":
			http.NotFound(w, r)
		default:
			w.WriteHeader(http.StatusTooManyRequests)
		}
	}))
	defer server.Close()

	checker := New(server.Client())
	checker.baseURL = server.URL

	tests := []struct {
		name   string
		status scout.Status
		detail string
	}{
		{name: "taken", status: scout.StatusTaken},
		{name: "free", status: scout.StatusFree},
		{name: "limited", status: scout.StatusUnknown, detail: "HTTP 429"},
		{name: "UPPER", status: scout.StatusUnknown, detail: "invalid npm name"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := checker.Check(context.Background(), tt.name)
			if len(got) != 1 || got[0].Status != tt.status || got[0].Detail != tt.detail {
				t.Fatalf("Check() = %#v", got)
			}
		})
	}
}
