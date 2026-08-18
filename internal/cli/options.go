package cli

import (
	"fmt"
	"strings"
	"time"
)

// Options is the parsed command line configuration.
type Options struct {
	Name    string
	TLDs    []string
	NPM     bool
	GitHub  bool
	Timeout time.Duration
	Help    bool
	Version bool
}

// Parse accepts flags before or after the name, including the order shown in
// the README: namescout potentialname --npm.
func Parse(args []string) (Options, error) {
	opts := Options{Timeout: 10 * time.Second}
	var names []string
	flagsEnabled := true

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if flagsEnabled && arg == "--" {
			flagsEnabled = false
			continue
		}
		if !flagsEnabled || !strings.HasPrefix(arg, "-") || arg == "-" {
			names = append(names, arg)
			continue
		}

		switch {
		case arg == "-h" || arg == "--help":
			opts.Help = true
		case arg == "--version":
			opts.Version = true
		case arg == "--npm":
			opts.NPM = true
		case arg == "--github":
			opts.GitHub = true
		case arg == "--tld":
			i++
			if i >= len(args) {
				return Options{}, fmt.Errorf("--tld requires a comma-separated value")
			}
			if err := addTLDs(&opts, args[i]); err != nil {
				return Options{}, err
			}
		case strings.HasPrefix(arg, "--tld="):
			if err := addTLDs(&opts, strings.TrimPrefix(arg, "--tld=")); err != nil {
				return Options{}, err
			}
		case arg == "--timeout":
			i++
			if i >= len(args) {
				return Options{}, fmt.Errorf("--timeout requires a duration")
			}
			if err := setTimeout(&opts, args[i]); err != nil {
				return Options{}, err
			}
		case strings.HasPrefix(arg, "--timeout="):
			if err := setTimeout(&opts, strings.TrimPrefix(arg, "--timeout=")); err != nil {
				return Options{}, err
			}
		default:
			return Options{}, fmt.Errorf("unknown option %q", arg)
		}
	}

	if opts.Help || opts.Version {
		return opts, nil
	}
	if len(names) != 1 {
		return Options{}, fmt.Errorf("expected exactly one name")
	}
	opts.Name = strings.ToLower(strings.TrimSpace(names[0]))
	if opts.Name == "" {
		return Options{}, fmt.Errorf("name cannot be empty")
	}
	if len(opts.TLDs) == 0 && !opts.NPM && !opts.GitHub {
		return Options{}, fmt.Errorf("select at least one of --tld, --npm, or --github")
	}
	return opts, nil
}

func addTLDs(opts *Options, value string) error {
	seen := make(map[string]bool, len(opts.TLDs))
	for _, tld := range opts.TLDs {
		seen[tld] = true
	}
	for _, part := range strings.Split(value, ",") {
		tld := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(part), "."))
		if tld == "" {
			return fmt.Errorf("--tld contains an empty TLD")
		}
		if !seen[tld] {
			opts.TLDs = append(opts.TLDs, tld)
			seen[tld] = true
		}
	}
	return nil
}

func setTimeout(opts *Options, value string) error {
	duration, err := time.ParseDuration(value)
	if err != nil || duration <= 0 {
		return fmt.Errorf("invalid timeout %q", value)
	}
	opts.Timeout = duration
	return nil
}
