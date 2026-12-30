package validator

import (
	"strings"
	"testing"
)

func TestHostnameTotalLength(t *testing.T) {
	validate := New()

	// 63+1+63+1+63+1+61 = 253 characters: the longest valid hostname.
	maxHostname := strings.Repeat(strings.Repeat("a", 63)+".", 3) + strings.Repeat("a", 61)
	if len(maxHostname) != 253 {
		t.Fatalf("test hostname is %d characters, want 253", len(maxHostname))
	}

	for _, tag := range []string{"hostname", "hostname_rfc1123"} {
		if errs := validate.Var(maxHostname, tag); errs != nil {
			t.Errorf("%s rejected a 253-character hostname: %v", tag, errs)
		}
		if errs := validate.Var(maxHostname+"a", tag); errs == nil {
			t.Errorf("%s accepted a 254-character hostname", tag)
		}
	}

	if errs := validate.Var(maxHostname+":80", "hostname_port"); errs != nil {
		t.Errorf("hostname_port rejected a 253-character hostname: %v", errs)
	}
	if errs := validate.Var(maxHostname+"a:80", "hostname_port"); errs == nil {
		t.Errorf("hostname_port accepted a 254-character hostname")
	}
}
