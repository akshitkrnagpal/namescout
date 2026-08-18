// Package domain checks domain registration through authoritative RDAP services.
package domain

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/akshitkrnagpal/namescout/scout"
)

const bootstrapURL = "https://data.iana.org/rdap/dns.json"
const ianaWhoisServer = "whois.iana.org"

type whoisQueryFunc func(ctx context.Context, server, query string) (string, error)

// Checker checks one name against a set of TLDs.
type Checker struct {
	client       *http.Client
	tlds         []string
	bootstrapURL string
	whoisQuery   whoisQueryFunc
}

// New creates a domain checker. TLDs must not include a leading dot.
func New(client *http.Client, tlds []string) *Checker {
	return &Checker{
		client:       client,
		tlds:         append([]string(nil), tlds...),
		bootstrapURL: bootstrapURL,
		whoisQuery:   queryWhois,
	}
}

type bootstrap struct {
	Services [][][]string `json:"services"`
}

// Check discovers the authoritative RDAP service once, then checks TLDs in
// parallel. Results retain the TLD order supplied to New.
func (c *Checker) Check(ctx context.Context, name string) []scout.Result {
	results := make([]scout.Result, len(c.tlds))
	for i, tld := range c.tlds {
		results[i].Target = "." + tld
	}

	if !validLabel(name) {
		for i := range results {
			results[i].Status = scout.StatusUnknown
			results[i].Detail = "invalid domain label"
		}
		return results
	}

	services, err := c.services(ctx)
	if err != nil {
		detail := "RDAP discovery: " + shortError(err)
		for i := range results {
			results[i].Status = scout.StatusUnknown
			results[i].Detail = detail
		}
		return results
	}

	var wg sync.WaitGroup
	wg.Add(len(c.tlds))
	for i, tld := range c.tlds {
		go func() {
			defer wg.Done()
			if !validLabel(tld) {
				results[i].Status = scout.StatusUnknown
				results[i].Detail = "invalid TLD"
				return
			}

			baseURL, ok := services[strings.ToLower(tld)]
			if !ok {
				results[i] = c.checkWhois(ctx, tld, name+"."+tld, results[i].Target)
				return
			}
			results[i] = c.checkDomain(ctx, baseURL, name+"."+tld, results[i].Target)
		}()
	}
	wg.Wait()
	return results
}

func (c *Checker) checkWhois(ctx context.Context, tld, domainName, target string) scout.Result {
	discovery, err := c.whoisQuery(ctx, ianaWhoisServer, tld)
	if err != nil {
		return scout.Result{Target: target, Status: scout.StatusUnknown, Detail: "WHOIS discovery: " + shortError(err)}
	}
	server := whoisServer(discovery)
	if server == "" {
		return scout.Result{Target: target, Status: scout.StatusUnknown, Detail: "no RDAP or WHOIS service"}
	}

	response, err := c.whoisQuery(ctx, server, domainName)
	if err != nil {
		return scout.Result{Target: target, Status: scout.StatusUnknown, Detail: "WHOIS: " + shortError(err)}
	}
	status := classifyWhois(response)
	result := scout.Result{Target: target, Status: status}
	if status == scout.StatusUnknown {
		result.Detail = "unrecognized WHOIS response"
	}
	return result
}

func queryWhois(ctx context.Context, server, query string) (string, error) {
	if !validWhoisServer(server) {
		return "", fmt.Errorf("invalid server")
	}
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", net.JoinHostPort(server, "43"))
	if err != nil {
		return "", err
	}
	defer conn.Close()
	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(deadline); err != nil {
			return "", err
		}
	}
	if _, err := io.WriteString(conn, query+"\r\n"); err != nil {
		return "", err
	}
	body, err := io.ReadAll(io.LimitReader(conn, 1<<20))
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func whoisServer(response string) string {
	for _, line := range strings.Split(response, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if ok && strings.EqualFold(strings.TrimSpace(key), "whois") {
			server := strings.TrimSpace(value)
			if validWhoisServer(server) {
				return server
			}
		}
	}
	return ""
}

func validWhoisServer(server string) bool {
	if server == "" || len(server) > 253 || server[0] == '-' || server[len(server)-1] == '-' {
		return false
	}
	for _, r := range server {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '-' && r != '.' {
			return false
		}
	}
	return true
}

func classifyWhois(response string) scout.Status {
	for _, rawLine := range strings.Split(strings.ToLower(response), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "%") || strings.HasPrefix(line, ">>>") {
			continue
		}
		for _, marker := range []string{
			"domain not found", "no match for", "no data found", "no entries found",
			"no such domain", "available for registration", "status: available", "status: free",
		} {
			if strings.HasPrefix(line, marker) {
				return scout.StatusFree
			}
		}
	}

	lower := strings.ToLower(response)
	for _, marker := range []string{"domain name:", "domain-name:", "registrar:", "registrant:"} {
		if strings.Contains(lower, marker) {
			return scout.StatusTaken
		}
	}
	return scout.StatusUnknown
}

func (c *Checker) services(ctx context.Context) (map[string]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.bootstrapURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "namescout")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	var data bootstrap
	decoder := json.NewDecoder(io.LimitReader(resp.Body, 8<<20))
	if err := decoder.Decode(&data); err != nil {
		return nil, fmt.Errorf("invalid response: %w", err)
	}

	services := make(map[string]string)
	for _, entry := range data.Services {
		if len(entry) < 2 {
			continue
		}
		serviceURL := preferredURL(entry[1])
		if serviceURL == "" {
			continue
		}
		for _, tld := range entry[0] {
			services[strings.ToLower(tld)] = serviceURL
		}
	}
	return services, nil
}

func preferredURL(urls []string) string {
	for _, candidate := range urls {
		if strings.HasPrefix(strings.ToLower(candidate), "https://") {
			return candidate
		}
	}
	if len(urls) > 0 {
		return urls[0]
	}
	return ""
}

func (c *Checker) checkDomain(ctx context.Context, baseURL, domainName, target string) scout.Result {
	endpoint := strings.TrimRight(baseURL, "/") + "/domain/" + url.PathEscape(domainName)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return scout.Result{Target: target, Status: scout.StatusUnknown, Detail: shortError(err)}
	}
	req.Header.Set("Accept", "application/rdap+json, application/json")
	req.Header.Set("User-Agent", "namescout")

	resp, err := c.client.Do(req)
	if err != nil {
		return scout.Result{Target: target, Status: scout.StatusUnknown, Detail: shortError(err)}
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		return scout.Result{Target: target, Status: scout.StatusTaken}
	case http.StatusNotFound:
		return scout.Result{Target: target, Status: scout.StatusFree}
	default:
		return scout.Result{
			Target: target,
			Status: scout.StatusUnknown,
			Detail: fmt.Sprintf("HTTP %d", resp.StatusCode),
		}
	}
}

func validLabel(label string) bool {
	if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
		return false
	}
	for _, r := range label {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '-' {
			return false
		}
	}
	return true
}

func shortError(err error) string {
	if err == nil {
		return "unknown error"
	}
	if strings.Contains(err.Error(), "context deadline exceeded") {
		return "timeout"
	}
	if strings.Contains(err.Error(), "context canceled") {
		return "canceled"
	}
	return err.Error()
}
