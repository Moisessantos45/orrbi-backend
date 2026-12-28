package utils

import (
	"os"
	"strings"
)

const defaultDemoEmailDomains = "@demo.orrbi.local,@orrbi.test"

func DemoEmailDomains() []string {
	raw := strings.TrimSpace(os.Getenv("DEMO_EMAIL_DOMAINS"))
	if raw == "" {
		raw = defaultDemoEmailDomains
	}
	if strings.EqualFold(raw, "none") || strings.EqualFold(raw, "off") {
		return nil
	}

	parts := strings.Split(raw, ",")
	domains := make([]string, 0, len(parts))
	for _, p := range parts {
		d := strings.ToLower(strings.TrimSpace(p))
		if d == "" {
			continue
		}
		if !strings.HasPrefix(d, "@") {
			d = "@" + d
		}
		domains = append(domains, d)
	}
	return domains
}

func IsDemoEmail(email string) bool {
	normalized := strings.ToLower(strings.TrimSpace(email))
	if normalized == "" || !strings.Contains(normalized, "@") {
		return false
	}
	for _, suffix := range DemoEmailDomains() {
		if strings.HasSuffix(normalized, suffix) {
			return true
		}
	}
	return false
}
