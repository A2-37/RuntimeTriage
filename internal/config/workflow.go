package config

import (
	"bytes"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Runtime is a version declaration from one setup action. Line is one-based.
type Runtime struct {
	Tool        string
	Versions    []string
	Line        int
	Unresolved  bool
	Reason      string
	VersionFile string
	FromEnv     bool
}

const (
	maxWorkflowBytes  = 512 << 10
	maxWorkflowLines  = 10000
	maxWorkflowDepth  = 32
	maxWorkflowIndent = 128
	maxMatrixValues   = 128
)

type workflowLine struct {
	text   string
	number int
	indent int
}

type workflowNode struct {
	value  string
	number int
	fields map[string]*workflowNode
	keys   []string
	items  []*workflowNode
}

// Workflow extracts supported setup actions from a bounded GitHub Actions YAML subset.
func Workflow(data []byte) []Runtime {
	unknown := []Runtime{{Tool: "unknown", Unresolved: true, Reason: "unsupported workflow structure or input limit"}}
	if len(data) > maxWorkflowBytes || bytes.Count(data, []byte{'\n'}) >= maxWorkflowLines ||
		!utf8.Valid(data) || bytes.ContainsFunc(data, func(r rune) bool {
		return (r < ' ' && r != '\n' && r != '\r' && r != '\t') || r == 0x7f
	}) {
		return unknown
	}
	lines := make([]workflowLine, 0)
	documentStart := false
	for i, raw := range strings.Split(strings.TrimPrefix(string(data), "\ufeff"), "\n") {
		indent := len(raw) - len(strings.TrimLeft(raw, " "))
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || trimmed[0] == '#' {
			continue
		}
		if indent > maxWorkflowIndent || raw[indent] == '\t' {
			return unknown
		}
		if indent == 0 && workflowText(trimmed) == "---" {
			if documentStart || len(lines) > 0 {
				return unknown
			}
			documentStart = true
			continue
		}
		lines = append(lines, workflowLine{trimmed, i + 1, indent})
	}
	if len(lines) == 0 {
		return nil
	}
	pos := 0
	root, ok := workflowBlock(lines, &pos, 0, 0)
	if !ok || pos != len(lines) || root.fields == nil {
		return unknown
	}
	jobs := root.fields["jobs"]
	if jobs == nil || jobs.value == "{}" {
		return nil
	}
	if jobs.fields == nil {
		return unknown
	}
	var result []Runtime
	for _, key := range jobs.keys {
		job := jobs.fields[key]
		steps := job.fields["steps"]
		if job.fields == nil || job.fields["uses"] != nil || (steps != nil && steps.items == nil && steps.value != "[]") {
			reason := "unsupported job or steps"
			if job.fields["uses"] != nil {
				reason = "reusable workflow call"
			}
			result = append(result, Runtime{Tool: "unknown", Line: job.number, Unresolved: true, Reason: reason})
			continue
		}
		if steps == nil {
			continue
		}
		staticEnv := true
		rootCheckout := false
		for _, setup := range steps.items {
			uses := setup.fields["uses"]
			canUseEnv, canUseFile := staticEnv, rootCheckout
			staticEnv, rootCheckout = false, false
			if uses == nil {
				if setup.fields == nil {
					result = append(result, Runtime{Tool: "unknown", Line: setup.number, Unresolved: true, Reason: "unsupported step structure"})
				}
				continue
			}
			action, valid := workflowScalar(uses.value)
			repo, ref, pinned := strings.Cut(strings.ToLower(action), "@")
			var tool, input string
			switch repo {
			case "actions/checkout":
				if valid && pinned && ref != "" && !strings.ContainsAny(ref, "$ {}@") && setup.fields["if"] == nil {
					staticEnv = canUseEnv
					with := setup.fields["with"]
					rootCheckout = with == nil || with.fields != nil && with.fields["ref"] == nil && with.fields["repository"] == nil && with.fields["path"] == nil && with.fields["sparse-checkout"] == nil
				}
				continue
			case "actions/setup-node":
				tool, input = "node", "node-version"
			case "actions/setup-python":
				tool, input = "python", "python-version"
			default:
				if !valid || action == "" || strings.ContainsAny(action[:1], "&*!") || strings.Contains(action, "${{") {
					result = append(result, Runtime{Tool: "unknown", Line: uses.number, Unresolved: true, Reason: "dynamic or unsupported action"})
				}
				continue
			}
			runtime := Runtime{Tool: tool, Line: uses.number, Unresolved: true}
			switch {
			case !valid || !pinned || ref == "" || strings.ContainsAny(ref, " \t@") || strings.Contains(ref, "${{"):
				runtime.Reason = "dynamic or unsupported action"
			case job.fields["if"] != nil || setup.fields["if"] != nil:
				runtime.Reason = "conditional job or setup step"
			default:
				runtime.resolve(root, job, setup, input, canUseEnv, canUseFile)
			}
			result = append(result, runtime)
		}
	}
	return result
}

func (rt *Runtime) resolve(root, job, step *workflowNode, input string, staticEnv, rootCheckout bool) {
	with := step.fields["with"]
	if with == nil {
		rt.Reason = "no version selected by setup action"
		return
	}
	if with.fields == nil {
		rt.Reason = "unsupported setup inputs"
		return
	}
	d := with.fields[input]
	file := with.fields[input+"-file"]
	if file != nil {
		rt.Line = file.number
		name, ok := workflowScalar(file.value)
		name = strings.TrimPrefix(name, "./")
		// Reuse the scan's allowlisted root declarations. Never open a path supplied by YAML.
		if !ok || d != nil || !rootCheckout || !(rt.Tool == "python" && name == ".python-version" || rt.Tool == "node" && (name == ".nvmrc" || name == ".node-version")) {
			rt.Reason = "unverified version file or checkout"
			return
		}
		rt.VersionFile = name
		rt.Unresolved = false
		return
	}
	if d == nil {
		rt.Reason = "no version selected by setup action"
		return
	}
	rt.Line = d.number
	s, ok := workflowScalar(d.value)
	if !ok {
		rt.Reason = "unsupported version scalar"
		return
	}
	if strings.HasPrefix(s, "${{") && strings.HasSuffix(s, "}}") {
		ref := strings.TrimSpace(s[3 : len(s)-2])
		if key, env := strings.CutPrefix(ref, "env."); env {
			rt.FromEnv = true
			if staticEnv && envKey.MatchString(key) {
				for _, scope := range []*workflowNode{step, job, root} {
					m := scope.fields["env"]
					if m == nil {
						continue
					}
					if m.fields == nil {
						break
					}
					v := m.fields[key]
					if v == nil {
						continue
					}
					if literal, valid := workflowScalar(v.value); valid && validWorkflowVersion(v.value, literal) {
						rt.Versions = []string{literal}
						rt.Unresolved = false
					}
					break
				}
			}
			if rt.Unresolved {
				rt.Reason = "unverified workflow environment expression"
			}
			return
		}
	}
	rt.Versions = workflowVersions(job, d.value)
	rt.Unresolved = len(rt.Versions) == 0
	if !rt.Unresolved {
		return
	}
	switch {
	case strings.HasPrefix(strings.ToLower(s), "lts/"):
		rt.Reason = "moving runtime alias"
	case strings.Contains(s, "${{") && strings.Contains(s, "matrix"):
		rt.Reason = "unsupported or dynamic matrix"
	case strings.Contains(s, "${{"):
		rt.Reason = "dynamic expression"
	default:
		rt.Reason = "unsupported version scalar"
	}
}

// shortcut: supports indented block maps and sequences, use a bounded YAML parser to support aliases or general flow maps.
func workflowBlock(lines []workflowLine, pos *int, indent, depth int) (*workflowNode, bool) {
	block := &workflowNode{number: lines[*pos].number}
	isSequence := sequenceItem(workflowText(lines[*pos].text))
	if depth > maxWorkflowDepth || lines[*pos].indent != indent {
		return nil, false
	}
	if isSequence {
		block.items = []*workflowNode{}
	} else {
		block.fields = make(map[string]*workflowNode)
	}
	for *pos < len(lines) && lines[*pos].indent == indent {
		line := lines[*pos]
		content := workflowText(line.text)
		if sequenceItem(content) != isSequence {
			break
		}
		if isSequence {
			item := strings.TrimLeft(content[1:], " ")
			if _, _, ok := workflowPair(item); ok {
				width := len(content) - len(item)
				lines[*pos] = workflowLine{item, line.number, indent + width}
				var valid bool
				var child *workflowNode
				child, valid = workflowBlock(lines, pos, indent+width, depth+1)
				if !valid {
					return nil, false
				}
				block.items = append(block.items, child)
			} else {
				(*pos)++
				child, valid := workflowValue(item, line, lines, pos, depth, false)
				if !valid {
					return nil, false
				}
				block.items = append(block.items, child)
			}
			continue
		}

		key, value, ok := workflowPair(content)
		if !ok || key == "<<" || block.fields[key] != nil {
			return nil, false
		}
		(*pos)++
		child, valid := workflowValue(value, line, lines, pos, depth, true)
		if !valid {
			return nil, false
		}
		block.keys = append(block.keys, key)
		block.fields[key] = child
	}
	return block, true
}

func workflowValue(value string, line workflowLine, lines []workflowLine, pos *int, depth int, indentless bool) (*workflowNode, bool) {
	node := &workflowNode{value: value, number: line.number}
	if *pos == len(lines) {
		return node, true
	}
	next := lines[*pos]
	if next.indent > line.indent {
		if value == "" {
			return workflowBlock(lines, pos, next.indent, depth+1)
		}
		if value[0] == '|' || value[0] == '>' {
			for *pos < len(lines) && lines[*pos].indent > line.indent {
				(*pos)++
			}
			return node, true
		}
		return nil, false
	}
	if value == "" && indentless && next.indent == line.indent && sequenceItem(workflowText(next.text)) {
		return workflowBlock(lines, pos, next.indent, depth+1)
	}
	return node, true
}

func sequenceItem(s string) bool {
	return s == "-" || strings.HasPrefix(s, "- ")
}

func workflowPair(s string) (string, string, bool) {
	pos, balanced := flowDelimiter(s, ':')
	if !balanced || pos <= 0 || (pos+1 < len(s) && s[pos+1] != ' ' && s[pos+1] != '\t') {
		return "", "", false
	}
	key, ok := workflowScalar(strings.TrimSpace(s[:pos]))
	if !ok || key == "" || strings.ContainsAny(key, "[]{}&*!#") || key[0] == '-' || key[0] == '%' {
		return "", "", false
	}
	return key, strings.TrimSpace(s[pos+1:]), true
}

func workflowText(s string) string {
	if i, _ := flowDelimiter(s, '#'); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return s
}

// flowDelimiter finds punctuation outside quoted scalars.
func flowDelimiter(s string, delimiter byte) (int, bool) {
	var quote byte
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if quote != 0 {
			switch {
			case quote == '"' && ch == '\\':
				i++
			case quote == '\'' && ch == '\'' && i+1 < len(s) && s[i+1] == '\'':
				i++
			case ch == quote:
				quote = 0
			}
			continue
		}
		if ch == delimiter && (ch != '#' || i == 0 || s[i-1] == ' ' || s[i-1] == '\t') {
			return i, true
		}
		if (ch == '\'' || ch == '"') && (i == 0 || strings.ContainsRune(" \t[:,{", rune(s[i-1]))) {
			quote = ch
		}
	}
	return -1, quote == 0
}

// shortcut: single-line scalars with literal double quotes only, expand with a full YAML parser if escaped values are needed.
func workflowScalar(s string) (string, bool) {
	if len(s) == 0 {
		return "", true
	}
	switch s[0] {
	case '"':
		if len(s) < 2 || s[len(s)-1] != '"' || strings.ContainsAny(s[1:len(s)-1], "\"\\") {
			return "", false
		}
		return s[1 : len(s)-1], true
	case '\'':
		if len(s) < 2 || s[len(s)-1] != '\'' {
			return "", false
		}
		body := s[1 : len(s)-1]
		if strings.Contains(strings.ReplaceAll(body, "''", ""), "'") {
			return "", false
		}
		return strings.ReplaceAll(body, "''", "'"), true
	case '!', '&', '*', '|', '>':
		return "", false
	default:
		return s, true
	}
}

func workflowVersions(job *workflowNode, value string) []string {
	s, ok := workflowScalar(value)
	if !ok {
		return nil
	}
	if validWorkflowVersion(value, s) {
		return []string{s}
	}
	// shortcut: one literal matrix axis without include/exclude, expand if full matrix evaluation is needed.
	if !strings.HasPrefix(s, "${{") || !strings.HasSuffix(s, "}}") {
		return nil
	}
	reference := strings.TrimSpace(s[3 : len(s)-2])
	key, dotted := strings.CutPrefix(reference, "matrix.")
	if !dotted {
		index, indexed := strings.CutPrefix(reference, "matrix['")
		if !indexed {
			return nil
		}
		key, indexed = strings.CutSuffix(index, "']")
		if !indexed {
			return nil
		}
	}
	if key == "" || strings.ContainsAny(key, " .[]'\"\t{}") {
		return nil
	}
	strategy := job.fields["strategy"]
	if strategy == nil {
		return nil
	}
	matrix := strategy.fields["matrix"]
	if matrix == nil || matrix.fields["include"] != nil || matrix.fields["exclude"] != nil || matrix.fields[key] == nil {
		return nil
	}
	return workflowAxis(matrix.fields[key])
}

func workflowAxis(axis *workflowNode) []string {
	if len(axis.items) > maxMatrixValues || len(axis.value) > maxMatrixValues*140 {
		return nil
	}
	values := make([]string, 0, len(axis.items))
	for _, item := range axis.items {
		values = append(values, item.value)
	}
	if axis.items == nil {
		s := axis.value
		if !strings.HasPrefix(s, "[") || !strings.HasSuffix(s, "]") {
			return nil
		}
		s = strings.TrimSpace(s[1 : len(s)-1])
		for len(s) > 0 {
			if len(values) >= maxMatrixValues {
				return nil
			}
			i, balanced := flowDelimiter(s, ',')
			if !balanced {
				return nil
			}
			if i < 0 {
				values = append(values, s)
				break
			}
			values = append(values, strings.TrimSpace(s[:i]))
			s = strings.TrimSpace(s[i+1:])
		}
	}
	result := make([]string, 0, len(values))
	seen := make(map[string]bool)
	for _, value := range values {
		version, ok := workflowScalar(value)
		if !ok || !validWorkflowVersion(value, version) {
			return nil
		}
		if !seen[version] {
			seen[version] = true
			result = append(result, version)
		}
	}
	return result
}

func validWorkflowVersion(raw, s string) bool {
	if len(s) == 0 || len(s) > 128 {
		return false
	}
	if raw == s && strings.Contains(s, ".") {
		// YAML may coerce an unquoted 3.10 into the numeric value 3.1.
		if n, err := strconv.ParseFloat(s, 64); err == nil && strconv.FormatFloat(n, 'f', -1, 64) != s {
			return false
		}
	}
	if s == "*" || s == "x" || s == "X" {
		return true
	}
	hasDigit := false
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			hasDigit = true
		} else if !strings.ContainsRune("vV.xX*<>=~^|, +-!", rune(s[i])) {
			return false
		}
	}
	return hasDigit
}
