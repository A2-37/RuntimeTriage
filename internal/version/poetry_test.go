package version

import "testing"

func TestParsePoetry(t *testing.T) {
	for _, c := range []struct{ spec, in, out string }{
		{"^3.9", "3.13.2", "4.0.0"},
		{"~3.11", "3.11.8", "3.12.0"},
		{"3.11", "3.11.0", "3.11.1"},
		{"!=3.9.2,>=3.8,<4", "3.9.3", "3.9.2"},
		{"^3.8 || >=4.1,<5", "4.5.0", "4.0.0"},
		{"3.11.*", "3.11.9", "3.12.0"},
		{"*", "3.0.0", ""},
	} {
		r, ok := ParsePoetry(c.spec)
		if !ok || !r.Contains(c.in) || (c.out != "" && r.Contains(c.out)) {
			t.Errorf("%s: %s %v", c.spec, r, ok)
		}
	}
	for _, spec := range []string{"3.13rc1", "^3.9,", "^3.9 ||", "^*", "3.x", "main"} {
		if r, ok := ParsePoetry(spec); ok {
			t.Errorf("accepted %q as %v", spec, r)
		}
	}
	if _, ok := Parse("^3.9", true); ok {
		t.Fatal("accepted Poetry syntax in PEP 440")
	}
}
