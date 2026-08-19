package cli

import (
	"reflect"
	"testing"
	"time"
)

func TestParseExample(t *testing.T) {
	got, err := Parse([]string{"PotentialName", "--tld", "com,.dev,io", "--npm", "package,org", "--github", "--timeout=3s"})
	if err != nil {
		t.Fatal(err)
	}

	if got.Name != "potentialname" || !got.GitHub || got.Timeout != 3*time.Second {
		t.Fatalf("unexpected options: %#v", got)
	}
	if want := []string{"package", "org"}; !reflect.DeepEqual(got.NPMTargets, want) {
		t.Fatalf("npm targets = %#v, want %#v", got.NPMTargets, want)
	}
	if want := []string{"com", "dev", "io"}; !reflect.DeepEqual(got.TLDs, want) {
		t.Fatalf("TLDs = %#v, want %#v", got.TLDs, want)
	}
}

func TestParseNPMTargetSelections(t *testing.T) {
	tests := []struct {
		args []string
		want []string
	}{
		{args: []string{"name", "--npm", "package"}, want: []string{"package"}},
		{args: []string{"--npm", "org", "name"}, want: []string{"org"}},
		{args: []string{"name", "--npm=org,package"}, want: []string{"org", "package"}},
		{args: []string{"--npm", "--github", "name"}, want: []string{"package", "org"}},
	}
	for _, tt := range tests {
		got, err := Parse(tt.args)
		if err != nil {
			t.Fatalf("Parse(%q): %v", tt.args, err)
		}
		if !reflect.DeepEqual(got.NPMTargets, tt.want) {
			t.Errorf("Parse(%q) npm targets = %#v, want %#v", tt.args, got.NPMTargets, tt.want)
		}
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
		{"name", "--npm=team"},
	}
	for _, args := range tests {
		if _, err := Parse(args); err == nil {
			t.Errorf("Parse(%q) unexpectedly succeeded", args)
		}
	}
}
