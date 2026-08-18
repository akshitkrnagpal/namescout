package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/akshitkrnagpal/namescout/scout"
)

func TestWriteTableCompact(t *testing.T) {
	var out bytes.Buffer
	err := WriteTable(&out, []scout.Result{
		{Target: ".com", Status: scout.StatusTaken},
		{Target: "npm", Status: scout.StatusFree},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "TARGET  STATUS\n.com    taken\nnpm     free\n"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestWriteTableAddsDetailOnlyWhenNeeded(t *testing.T) {
	var out bytes.Buffer
	err := WriteTable(&out, []scout.Result{
		{Target: "github", Status: scout.StatusUnknown, Detail: "HTTP 429"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "DETAIL") || !strings.Contains(got, "HTTP 429") {
		t.Fatalf("output = %q", got)
	}
}
