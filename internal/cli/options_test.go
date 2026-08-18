package cli

import (
	"reflect"
	"testing"
	"time"
)

func TestParseExample(t *testing.T) {
	got, err := Parse([]string{"PotentialName", "--tld", "com,.dev,io", "--npm", "--github", "--timeout=3s"})
	if err != nil {
		t.Fatal(err)
	}

	if got.Name != "potentialname" || !got.NPM || !got.GitHub || got.Timeout != 3*time.Second {
		t.Fatalf("unexpected options: %#v", got)
	}
	if want := []string{"com", "dev", "io"}; !reflect.DeepEqual(got.TLDs, want) {
		t.Fatalf("TLDs = %#v, want %#v", got.TLDs, want)
	}
}

func TestParseFlagsBeforeNameAndDeduplicatesTLDs(t *testing.T) {
	got, err := Parse([]string{"--npm", "--tld=com", "--tld", "com,dev", "name"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"com", "dev"}; !reflect.DeepEqual(got.TLDs, want) {
		t.Fatalf("TLDs = %#v, want %#v", got.TLDs, want)
	}
}

func TestParseErrors(t *testing.T) {
	tests := [][]string{
		{"name"},
		{"one", "two", "--npm"},
		{"name", "--wat"},
		{"name", "--tld", ""},
		{"name", "--npm", "--timeout", "0s"},
	}
	for _, args := range tests {
		if _, err := Parse(args); err == nil {
			t.Errorf("Parse(%q) unexpectedly succeeded", args)
		}
	}
}
