// Package version compares stable, numeric release constraints for diagnostics.
package version

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

const (
	maxSpec  = 1024
	maxTerms = 32
)

// Range is a union of sorted, disjoint intervals of stable releases.
// The zero value represents an unresolved constraint.
type Range struct {
	spans []interval
}

type release [3]int

func (v release) String() string {
	return fmt.Sprintf("%d.%d.%d", v[0], v[1], v[2])
}

func compare(a, b release) int {
	for i, n := range a {
		if n != b[i] {
			return cmp.Compare(n, b[i])
		}
	}
	return 0
}

func (v release) next(component int) release {
	v[component]++
	for i := component + 1; i < len(v); i++ {
		v[i] = 0
	}
	return v
}

type interval struct{ low, high release } // High bound is exclusive.

var (
	zero     = release{}
	infinity = release{1_000_000_001, 0, 0} // Larger than any parsed component or increment.
	universe = []interval{{zero, infinity}}
)

// Normalize returns the canonical form of a concrete version.
func Normalize(v string) (string, bool) {
	n, ok := concrete(v)
	if !ok {
		return "", false
	}
	return n.String(), true
}

func concrete(v string) (release, bool) {
	if len(v) > 80 {
		return release{}, false
	}
	n, count, wildcard, ok := parseRelease(strings.TrimSpace(v), false)
	return n, ok && count == 3 && !wildcard
}

// Contains checks whether a concrete version satisfies the constraint.
// Callers should use Normalize first to distinguish unsupported observations.
func (r Range) Contains(v string) bool {
	n, ok := concrete(v)
	if !ok {
		return false
	}
	for _, span := range r.spans {
		if compare(span.low, n) <= 0 && compare(n, span.high) < 0 {
			return true
		}
	}
	return false
}

// Compatible reports whether all supplied constraints admit a common release.
// Callers should pass only successfully parsed ranges.
func Compatible(rs ...Range) bool {
	common := universe
	for _, r := range rs {
		common = intersect(common, r.spans)
		if len(common) == 0 {
			return false
		}
	}
	return true
}

// String describes the normalized constraint without copying input text.
func (r Range) String() string {
	if r.spans == nil {
		return "unresolved"
	}
	if len(r.spans) == 0 {
		return "no numeric versions"
	}
	parts := make([]string, 0, len(r.spans))
	for _, span := range r.spans {
		p := ""
		switch {
		case span.low == zero && span.high == infinity:
			p = "*"
		case span.high == span.low.next(2):
			p = "=" + span.low.String()
		case span.low == zero:
			p = "<" + span.high.String()
		case span.high == infinity:
			p = ">=" + span.low.String()
		default:
			p = ">=" + span.low.String() + " <" + span.high.String()
		}
		parts = append(parts, p)
	}
	return strings.Join(parts, " || ")
}

// Parse accepts numeric constraints in the documented Python or Node subset.
// The returned bool is false if any part of the declaration is unsupported.
func Parse(spec string, python bool) (Range, bool) {
	return parseSpec(spec, python, false)
}

// ParsePEP440 parses project requirements that must have an explicit operator.
func ParsePEP440(spec string) (Range, bool) {
	if op, _ := splitOperator(strings.TrimSpace(spec)); op == "" {
		return Range{}, false
	}
	return Parse(spec, true)
}

// ParsePin accepts numeric runtime selections, including partial release series.
func ParsePin(spec string, python bool) (Range, bool) {
	if len(spec) > maxSpec {
		return Range{}, false
	}
	v, count, wildcard, ok := parseRelease(strings.TrimSpace(spec), python)
	if !ok || wildcard {
		return Range{}, false
	}
	return Range{[]interval{{v, v.next(count - 1)}}}, true
}

// ParsePoetry accepts numeric constraints from tool.poetry.dependencies.
func ParsePoetry(spec string) (Range, bool) {
	return parseSpec(spec, true, true)
}

func parseSpec(spec string, python, poetry bool) (Range, bool) {
	if len(spec) == 0 || len(spec) > maxSpec {
		return Range{}, false
	}
	if python && !poetry {
		spans, ok := parsePython(spec, false)
		return Range{spans}, ok
	}
	branches := strings.Split(spec, "||")
	if len(branches) > maxTerms {
		return Range{}, false
	}
	all := make([]interval, 0, len(branches))
	for _, branch := range branches {
		var spans []interval
		var ok bool
		if poetry {
			spans, ok = parsePython(branch, true)
		} else {
			spans, ok = parseNode(branch)
		}
		if !ok {
			return Range{}, false
		}
		all = append(all, spans...)
	}
	return Range{merge(all)}, true
}

func parsePython(spec string, poetry bool) ([]interval, bool) {
	terms := strings.Split(spec, ",")
	if len(terms) > maxTerms {
		return nil, false
	}
	spans := universe
	for _, term := range terms {
		term = strings.TrimSpace(term)
		op, number := splitOperator(term)
		if !poetry && len(terms) > 1 && op == "" {
			return nil, false
		}
		part, ok := constraint(op, strings.TrimSpace(number), true, poetry)
		if !ok {
			return nil, false
		}
		spans = intersect(spans, part)
	}
	return spans, true
}

func parseNode(branch string) ([]interval, bool) {
	fields := strings.Fields(branch)
	if len(fields) == 0 || len(fields) > maxTerms {
		return nil, false
	}
	if len(fields) == 3 && fields[1] == "-" {
		low, _, _, okLow := parseRelease(fields[0], false)
		high, count, _, okHigh := parseRelease(fields[2], false)
		if !okLow || !okHigh {
			return nil, false
		}
		if count == 0 {
			return intersect(universe, []interval{{low, infinity}}), true
		}
		return intersect(universe, []interval{{low, high.next(count - 1)}}), true
	}
	spans := universe
	for i := 0; i < len(fields); i++ {
		op, number := splitOperator(fields[i])
		if number == "" && i+1 < len(fields) {
			i++
			number = fields[i]
		}
		part, ok := constraint(op, number, false, false)
		if !ok {
			return nil, false
		}
		spans = intersect(spans, part)
	}
	return spans, true
}

func splitOperator(term string) (string, string) {
	number := strings.TrimLeft(term, "<>=~^!")
	return term[:len(term)-len(number)], number
}

func constraint(op, number string, python, poetry bool) ([]interval, bool) {
	v, count, wildcard, ok := parseRelease(number, python)
	if !ok {
		return nil, false
	}
	match := interval{v, infinity}
	if python {
		if poetry && op == "" {
			if number == "*" {
				return universe, true
			}
			op = "=="
		}
		switch op {
		case "", "==", "!=", "~=", ">", ">=", "<", "<=":
		case "^", "~":
			if !poetry {
				return nil, false
			}
		default:
			return nil, false
		}
		if wildcard && (count == 0 || (op != "==" && op != "!=")) {
			return nil, false
		}
	} else {
		switch op {
		case "", "=", "^", "~", ">", ">=", "<", "<=":
		default:
			return nil, false
		}
		if count == 0 {
			switch op {
			case "", "=", ">=", "<=":
				return universe, true
			default:
				return nil, false
			}
		}
	}
	upper := v.next(2)
	if wildcard || (!python && count < 3) || op == "" {
		upper = v.next(count - 1)
	}
	switch op {
	case "", "=", "==":
		match.high = upper
	case "!=":
		return intersect(universe, []interval{{zero, v}, {upper, infinity}}), true
	case ">":
		match.low = upper
	case ">=":
	case "<":
		match = interval{zero, v}
	case "<=":
		match = interval{zero, upper}
	case "^":
		component := 0
		for component+1 < count && v[component] == 0 {
			component++
		}
		match.high = v.next(component)
	case "~":
		match.high = v.next(min(1, count-1))
	case "~=":
		if count < 2 {
			return nil, false
		}
		match.high = v.next(count - 2)
	}
	return []interval{match}, true
}

func parseRelease(s string, python bool) (release, int, bool, bool) {
	var v release
	if strings.HasPrefix(s, "v") || (python && strings.HasPrefix(s, "V")) {
		s = s[1:]
	}
	parts := strings.Split(s, ".")
	if len(parts) > len(v) {
		return v, 0, false, false
	}
	count := 0
	wildcard := false
	for i, p := range parts {
		if p == "*" || (!python && (p == "x" || p == "X")) {
			wildcard = true
			if python && i != len(parts)-1 {
				return v, 0, false, false
			}
			continue
		}
		if wildcard || len(p) == 0 || len(p) > 9 || (!python && len(p) > 1 && p[0] == '0') {
			return v, 0, false, false
		}
		n, err := strconv.ParseUint(p, 10, 32)
		if err != nil {
			return v, 0, false, false
		}
		v[i] = int(n)
		count++
	}
	return v, count, wildcard, true
}

func intersect(a, b []interval) []interval {
	out := make([]interval, 0)
	for i, j := 0, 0; i < len(a) && j < len(b); {
		low := a[i].low
		if compare(b[j].low, low) > 0 {
			low = b[j].low
		}
		highOrder := compare(a[i].high, b[j].high)
		high := a[i].high
		if highOrder > 0 {
			high = b[j].high
		}
		if compare(low, high) < 0 {
			out = append(out, interval{low, high})
		}
		if highOrder <= 0 {
			i++
		}
		if highOrder >= 0 {
			j++
		}
	}
	return out
}

func merge(spans []interval) []interval {
	slices.SortFunc(spans, func(a, b interval) int { return compare(a.low, b.low) })
	out := spans[:0]
	for _, span := range spans {
		if len(out) == 0 || compare(out[len(out)-1].high, span.low) < 0 {
			out = append(out, span)
		} else if compare(out[len(out)-1].high, span.high) < 0 {
			out[len(out)-1].high = span.high
		}
	}
	return out
}
