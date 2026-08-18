package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/akshitkrnagpal/namescout/scout"
)

func TestChecker(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Errorf("Authorization = %q", got)
		}
		switch r.URL.Path {
		case "/users/taken":
			w.WriteHeader(http.StatusOK)
		case "/users/free":
			http.NotFound(w, r)
		default:
			w.WriteHeader(http.StatusForbidden)
		}
	}))
	defer server.Close()

	checker := New(server.Client(), "secret")
	checker.baseURL = server.URL

	tests := []struct {
		name   string
		status scout.Status
		detail string
	}{
		{name: "taken", status: scout.StatusTaken},
		{name: "free", status: scout.StatusFree},
		{name: "limited", status: scout.StatusUnknown, detail: "HTTP 403"},
		{name: "bad--name", status: scout.StatusUnknown, detail: "invalid GitHub name"},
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
