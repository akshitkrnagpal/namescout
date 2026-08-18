package domain

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/akshitkrnagpal/namescout/scout"
)

func TestChecker(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/bootstrap":
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"services":[[["com","dev"],[%q]]]}`, server.URL+"/rdap")
		case "/rdap/domain/available.com", "/rdap/domain/available.dev":
			http.NotFound(w, r)
		case "/rdap/domain/registered.com", "/rdap/domain/registered.dev":
			w.WriteHeader(http.StatusOK)
		default:
			t.Fatalf("unexpected request path: %s", r.URL.Path)
		}
	}))
	defer server.Close()

	checker := New(server.Client(), []string{"com", "dev"})
	checker.bootstrapURL = server.URL + "/bootstrap"

	got := checker.Check(context.Background(), "available")
	want := []scout.Result{
		{Target: ".com", Status: scout.StatusFree},
		{Target: ".dev", Status: scout.StatusFree},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("free results = %#v, want %#v", got, want)
	}

	got = checker.Check(context.Background(), "registered")
	want = []scout.Result{
		{Target: ".com", Status: scout.StatusTaken},
		{Target: ".dev", Status: scout.StatusTaken},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("taken results = %#v, want %#v", got, want)
	}
}

func TestCheckerInvalidLabelDoesNotMakeRequest(t *testing.T) {
	checker := New(http.DefaultClient, []string{"com"})
	got := checker.Check(context.Background(), "not.valid")

	if len(got) != 1 || got[0].Status != scout.StatusUnknown || got[0].Detail != "invalid domain label" {
		t.Fatalf("unexpected results: %#v", got)
	}
}

func TestCheckerFallsBackToWhois(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"services":[]}`)
	}))
	defer server.Close()

	checker := New(server.Client(), []string{"io"})
	checker.bootstrapURL = server.URL
	checker.whoisQuery = func(_ context.Context, server, query string) (string, error) {
		switch {
		case server == ianaWhoisServer && query == "io":
			return "whois: whois.nic.io\n", nil
		case server == "whois.nic.io" && query == "available.io":
			return "Domain not found.\n", nil
		case server == "whois.nic.io" && query == "registered.io":
			return "Domain Name: REGISTERED.IO\nRegistrar: Example\n", nil
		default:
			t.Fatalf("unexpected WHOIS query: server=%q query=%q", server, query)
			return "", nil
		}
	}

	if got := checker.Check(context.Background(), "available"); got[0].Status != scout.StatusFree {
		t.Fatalf("available result = %#v", got)
	}
	if got := checker.Check(context.Background(), "registered"); got[0].Status != scout.StatusTaken {
		t.Fatalf("registered result = %#v", got)
	}
}

func TestClassifyWhoisUnknown(t *testing.T) {
	if got := classifyWhois("Temporarily unavailable"); got != scout.StatusUnknown {
		t.Fatalf("classifyWhois() = %q", got)
	}
}

func TestPreferredURL(t *testing.T) {
	if got := preferredURL([]string{"http://example.test", "https://secure.test"}); got != "https://secure.test" {
		t.Fatalf("preferredURL() = %q", got)
	}
}
