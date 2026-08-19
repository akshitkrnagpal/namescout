package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/akshitkrnagpal/namescout/internal/cli"
	"github.com/akshitkrnagpal/namescout/providers/domain"
	"github.com/akshitkrnagpal/namescout/providers/github"
	"github.com/akshitkrnagpal/namescout/providers/npm"
	"github.com/akshitkrnagpal/namescout/scout"
)

var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, os.Getenv))
}

func run(args []string, stdout, stderr io.Writer, getenv func(string) string) int {
	opts, err := cli.Parse(args)
	if err != nil {
		fmt.Fprintf(stderr, "namescout: %v\n\n", err)
		writeUsage(stderr)
		return 2
	}
	if opts.Help {
		writeUsage(stdout)
		return 0
	}
	if opts.Version {
		fmt.Fprintln(stdout, version)
		return 0
	}

	client := &http.Client{}
	checkers := make([]scout.Checker, 0, 3)
	if len(opts.TLDs) > 0 {
		checkers = append(checkers, domain.New(client, opts.TLDs))
	}
	if len(opts.NPMTargets) > 0 {
		targets := make([]npm.Target, 0, len(opts.NPMTargets))
		for _, target := range opts.NPMTargets {
			switch target {
			case "package":
				targets = append(targets, npm.TargetPackage)
			case "org":
				targets = append(targets, npm.TargetOrg)
			}
		}
		checkers = append(checkers, npm.New(client, targets...))
	}
	if opts.GitHub {
		token := getenv("GITHUB_TOKEN")
		if token == "" {
			token = getenv("GH_TOKEN")
		}
		checkers = append(checkers, github.New(client, token))
	}

	ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
	defer cancel()
	results := scout.Run(ctx, opts.Name, checkers)
	if err := cli.WriteTable(stdout, results); err != nil {
		fmt.Fprintf(stderr, "namescout: write output: %v\n", err)
		return 1
	}
	for _, result := range results {
		if result.Status == scout.StatusUnknown {
			return 1
		}
	}
	return 0
}

func writeUsage(w io.Writer) {
	usage := `Usage:
  namescout <name> [--tld com,dev,io] [--npm package,org] [--github]

Options:
  --tld LIST       Check comma-separated domain TLDs (repeatable)
  --npm [TARGETS]  Check npm package, org, or both (default: package,org)
  --github         Check GitHub's shared user/org namespace
  --timeout VALUE  Overall timeout (default: 10s)
  --version        Print the version
  -h, --help       Show help

Environment:
  GITHUB_TOKEN or GH_TOKEN  Optional token for a higher API rate limit
`
	fmt.Fprint(w, strings.TrimLeft(usage, "\n"))
}
