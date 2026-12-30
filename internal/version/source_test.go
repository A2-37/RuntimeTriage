package version

import (
	"strings"
	"testing"
)

func TestSourceSpecificConstraints(t *testing.T) {
	if _, ok := ParsePin(strings.Repeat(" ", maxSpec)+"22", false); ok {
		t.Fatal("oversize pin accepted")
	}
	if _, ok := ParsePEP440("3.11"); ok {
		t.Fatal("bare version accepted as PEP 440")
	}
	if r, ok := ParsePEP440(">=3.11,<4"); !ok || !r.Contains("3.11.9") {
		t.Fatal(r, ok)
	}
	for _, tc := range []struct {
		value  string
		python bool
	}{
		{">=22", false}, {"22.x", false}, {"^22", false}, {"lts/*", false}, {">=3.11", true}, {"3.11.*", true},
	} {
		if _, ok := ParsePin(tc.value, tc.python); ok {
			t.Errorf("accepted unsupported pin %q", tc.value)
		}
	}
	for _, tc := range []struct {
		value, observed string
		python          bool
	}{
		{"v22", "22.13.1", false}, {"3.11", "3.11.9", true}, {"3.11.1", "3.11.1", true},
	} {
		if r, ok := ParsePin(tc.value, tc.python); !ok || !r.Contains(tc.observed) {
			t.Fatal(tc, r, ok)
		}
	}
}
