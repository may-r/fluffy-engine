package blocklist

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// ParseHosts parses a traditional /etc/hosts-format file (e.g. StevenBlack).
func ParseHosts(r io.Reader) ([]string, error) {
	var domains []string
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		ip := fields[0]
		if ip != "0.0.0.0" && ip != "127.0.0.1" {
			continue
		}
		domain := strings.ToLower(fields[1])
		if domain == "localhost" || domain == "local" ||
			strings.HasSuffix(domain, ".local") || domain == "broadcasthost" {
			continue
		}
		domains = append(domains, domain)
	}
	return domains, scanner.Err()
}

// ParseDomains parses a bare one-domain-per-line file (e.g. OISD, hagezi).
func ParseDomains(r io.Reader) ([]string, error) {
	var domains []string
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		domains = append(domains, strings.ToLower(line))
	}
	return domains, scanner.Err()
}

// ParseAdblock parses AdBlock/AdGuard filter syntax (e.g. ||ads.example.com^).
func ParseAdblock(r io.Reader) ([]string, error) {
	var domains []string
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "!") || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "@@") {
			continue
		}
		if strings.Contains(line, "##") || strings.Contains(line, "#@#") {
			continue
		}
		if !strings.HasPrefix(line, "||") {
			continue
		}
		line = strings.TrimPrefix(line, "||")
		// strip options and anchors
		if i := strings.IndexAny(line, "^$"); i >= 0 {
			line = line[:i]
		}
		// skip rules with paths or globs
		if strings.ContainsAny(line, "/") {
			continue
		}
		domain := strings.ToLower(strings.TrimSpace(line))
		if domain == "" {
			continue
		}
		domains = append(domains, domain)
	}
	return domains, scanner.Err()
}

// Parse dispatches to the correct parser based on format string.
func Parse(format string, r io.Reader) ([]string, error) {
	switch format {
	case "hosts":
		return ParseHosts(r)
	case "domains":
		return ParseDomains(r)
	case "adblock":
		return ParseAdblock(r)
	default:
		return nil, fmt.Errorf("unknown blocklist format: %q", format)
	}
}
