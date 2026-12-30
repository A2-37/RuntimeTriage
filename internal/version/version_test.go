package version

import (
	"strings"
	"testing"
)

func TestContains(t *testing.T) {
	for _, tt := range []struct {
		spec, match, miss string
		python            bool
	}{
		{"20", "v20.9.1", "21.0.0", false},
		{"20.4", "20.4.9", "20.5.0", false},
		{"20.4.0", "20.4.0", "20.4.1", false},
		{"3.11", "3.11.13", "3.12.0", true},
		{">= 18 <21", "20.10.0", "21.0.0", false},
		{">18 <=20", "20.4.0", "18.99.0", false},
		{">18.0.0", "18.0.1", "18.0.0", false},
		{"<=18.0.0", "18.0.0", "18.0.1", false},
		{"^20.1.1", "20.99.1", "21.0.0", false},
		{"^0.2.3", "0.2.9", "0.3.0", false},
		{"^0.0.3", "0.0.3", "0.0.4", false},
		{"^0.0", "0.0.3", "0.1.0", false},
		{"^0", "0.9.3", "1.0.0", false},
		{"~20", "20.3.9", "21.0.0", false},
		{"~20.3.4", "20.3.9", "20.4.0", false},
		{"20.X", "20.1.9", "21.0.0", false},
		{"20.3.*", "20.3.9", "20.4.0", false},
		{"20.3.x || 22", "22.3.9", "21.4.0", false},
		{"18 - 20", "20.9.0", "21.0.0", false},
		{"18 - *", "20.9.0", "17.99.0", false},
		{"18.3.4 - 20.1.2", "20.1.2", "20.1.3", false},
		{"=v20.3.4", "20.3.4", "20.3.9", false},
		{"==3.11", "3.11.0", "3.11.1", true},
		{"==3.11.*", "3.11.1", "3.12.0", true},
		{"~=3.9, !=3.11.*, <4", "3.12.0", "3.11.9", true},
		{"~=3.9.1", "3.9.2", "3.10.0", true},
		{" >= 3.8, != 3.9.0, <= 3.11 ", "3.11.0", "3.11.1", true},
		{"!=3.9.0", "3.9.1", "3.9.0", true},
		{"!=0.*", "1.1.1", "0.1.1", true},
		{">3.10", "3.10.1", "3.10.0", true},
		{"==V03.11", "3.11.0", "3.11.1", true},
	} {
		t.Run(tt.spec, func(t *testing.T) {
			r, ok := Parse(tt.spec, tt.python)
			if !ok {
				t.Fatalf("Parse(%q) failed", tt.spec)
			}
			if !r.Contains(tt.match) || r.Contains(tt.miss) {
				t.Fatalf("range %s should contain %s and exclude %s", r, tt.match, tt.miss)
			}
			if r.Contains("invalid") || r.Contains("20.0") {
				t.Fatal("accepted invalid or incomplete observed version")
			}
		})
	}
}

func TestUnsupported(t *testing.T) {
	for _, tt := range []struct {
		spec   string
		python bool
	}{
		{"", false}, {"lts/*", false}, {"latest", false}, {"20 || ", false},
		{"20.0.1-pre", false}, {"22.0.0+build", false}, {"20.x.1", false},
		{"20, 22", false}, {"!=20", false}, {"20.00.1", false},
		{">=20 && <24", false}, {">=", false}, {"^*", false},
		{"20 -", false}, {"- 20", false}, {"20 - 22.1 &", false},
		{"1.2.3.4", false}, {"9999999999", false}, {"+1", false},
		{"==3.12.0rc1", true}, {"3.12 || 3.13", true}, {"^3.12", true},
		{"~=3", true}, {">=3.11.*", true}, {"==3.x", true},
		{"==*", true}, {"==3.*.*", true}, {"3.11,", true}, {",>=3.11", true}, {">3.12.0; platform_system=='secret'", true},
		{strings.Repeat(" ", 1025) + "20", false},
		{strings.Repeat("20 || ", 32) + "20", false},
		{strings.Repeat(">=20 ", 32) + ">=20", false},
		{strings.Repeat(">=3,", 32) + ">=3", true},
	} {
		r, ok := Parse(tt.spec, tt.python)
		if ok || r.String() != "unresolved" {
			t.Errorf("Parse(%q) = %q, %t, want unresolved", tt.spec, r, ok)
		}
	}
}

func TestCompatible(t *testing.T) {
	r := func(spec string, python bool) Range {
		t.Helper()
		value, ok := Parse(spec, python)
		if !ok {
			t.Fatalf("parse %q", spec)
		}
		return value
	}
	a := r("18 || 20", false)
	b := r("18 || 22", false)
	c := r("20 || 22", false)
	empty := r(">20 <=20", false)
	for _, tt := range []struct {
		name  string
		want  bool
		input []Range
	}{
		{"no constraints", true, nil},
		{"zero value", false, []Range{{}}},
		{"empty", false, []Range{empty}},
		{"one", true, []Range{a}},
		{"intersection", true, []Range{a, b}},
		{"reverse", true, []Range{b, a}},
		{"pairwise only", false, []Range{a, b, c}},
		{"adjacent", false, []Range{r("<20", false), r(">=20", false)}},
		{"adjacent concrete", false, []Range{r(">20.0.0 <20.0.1", false)}},
		{"python exclusion", false, []Range{r(">=3.8, !=3.11.*", true), r("3.11", true)}},
	} {
		if got := Compatible(tt.input...); got != tt.want {
			t.Errorf("%s: Compatible(...) = %t, want %t", tt.name, got, tt.want)
		}
	}
	if empty.String() != "no numeric versions" {
		t.Errorf("empty range description = %q", empty)
	}
}

func TestNormalize(t *testing.T) {
	for _, tt := range []struct{ input, want string }{
		{"  v20.9.0\n", "20.9.0"},
		{"0.0.0", "0.0.0"},
		{"20.9", ""},
		{"20.09.0", ""},
		{"20.9.0-beta.1", ""},
		{"20.9.0+dev", ""},
		{"Python 3.10.0", ""},
		{"20.9.0\u001b", ""},
		{"../../20.9.0", ""},
		{strings.Repeat(" ", 81) + "20.9.0", ""},
	} {
		got, ok := Normalize(tt.input)
		if got != tt.want || ok != (tt.want != "") {
			t.Errorf("Normalize(%q) = %q, %t, want %q", tt.input, got, ok, tt.want)
		}
	}
}

func TestCanonicalDescription(t *testing.T) {
	for _, tt := range []struct{ input, want string }{
		{"20 || 21 || 20.1.0", ">=20.0.0 <22.0.0"},
		{"22 || 20", ">=20.0.0 <21.0.0 || >=22.0.0 <23.0.0"},
		{"v20.1.9", "=20.1.9"},
		{"  < 20.0  ", "<20.0.0"},
		{">= 20", ">=20.0.0"},
		{"*", "*"},
	} {
		r, ok := Parse(tt.input, false)
		if !ok || r.String() != tt.want {
			t.Errorf("Parse(%q) = %q, %t, want %q", tt.input, r, ok, tt.want)
		}
	}
}
