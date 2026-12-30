package config

import "testing"

func TestSupportedPinsAndIndependentPackageFields(t *testing.T) {
	var c Config
	c.Add(".nvmrc", []byte("# application runtime\r\n\r\n  v22.13.0 # LTS\r\n"))
	c.Add("package.json", []byte("{\"engines\":{\"node\":\">=22\", \"npm\":false},\"packageManager\":\"other@1.2.3\"}"))
	if len(c.Declarations) != 2 || c.Declarations[0].Spec != "v22.13.0" || c.Declarations[1].Spec != ">=22" || len(c.Issues) != 1 || c.Issues[0] != "package.json" {
		t.Fatalf("lost independent settings: %+v", c)
	}
	c.Add(".nvmrc", []byte("20 # old\n22\n"))
	if len(c.Declarations) != 2 || len(c.Issues) != 2 {
		t.Fatalf("ambiguous pin accepted: %+v", c)
	}
	c.Add(".nvmrc", []byte("unused = check later\n20\n"))
	if len(c.Declarations) != 3 || c.Declarations[2].Spec != "20" || len(c.Issues) != 2 {
		t.Fatalf("a reserved nvm setting hid the pin: %+v", c)
	}
	c.Add(".nvmrc", []byte("unused=first\nunused=second\n20\n"))
	if len(c.Declarations) != 3 || len(c.Issues) != 3 {
		t.Fatalf("accepted duplicate nvm setting: %+v", c)
	}
}

func TestTOMLIndependentMultilineAndQuotedKeys(t *testing.T) {
	for _, input := range []string{
		"# ''' is a comment\n[ 'project' ]\n\"requires-python\" = '>=3.11'\n",
		"['project']\ndescription = \"\"\"\n[project]\nrequires-python = \"<3.8\"\n\"\"\"\nrequires-python = '>=3.11'\n",
		"project . \"requires-python\" = '>=3.11' # dotted key\n",
		"[project]\nrequires-python = '>=3.11'\nclassifiers = [\n  \"\"\"line\nfake = 'value'\"\"\",\n]\n",
	} {
		var c Config
		c.Add("pyproject.toml", []byte(input))
		if len(c.Issues) != 0 || len(c.Declarations) != 1 || c.Declarations[0].Spec != ">=3.11" {
			t.Errorf("missed requirement: %+v", c)
		}
	}
	var c Config
	c.Add("pyproject.toml", []byte("[project]\nrequires-python = '>=3.11'\nother = '''\n"))
	if len(c.Issues) != 1 || len(c.Declarations) != 0 {
		t.Fatalf("accepted an unterminated multiline string: %+v", c)
	}
}

func TestDotenvMultilineAndAtomicInput(t *testing.T) {
	var c Config
	c.Add(".env.example", []byte("DOC=\"first line\nFAKE= # required\nlast line\"\nREAL= # required\n"))
	c.Add(".env", []byte("KEY=\"escaped \\\" quote\"\nMULTILINE='first\nlast'\nEMPTY=\"\" # comment\nHASH=foo# comment\n"))
	if len(c.Required) != 1 || c.Required[0].Key != "REAL" || c.Required[0].Source != ".env.example line 4" || len(c.Issues) != 0 ||
		c.Env["KEY"] != Present || c.Env["MULTILINE"] != Present || c.Env["EMPTY"] != Empty || c.Env["HASH"] != Present {
		t.Fatalf("unexpected environment metadata: %+v", c)
	}
	c.Add(".env.required", []byte("SHOULD_NOT_COMMIT\nINVALID KEY\n"))
	c.Add(".env", []byte("SHOULD_NOT_COMMIT=x\nBAD='unfinished\n"))
	if len(c.Issues) != 2 || len(c.Required) != 1 || c.Env["SHOULD_NOT_COMMIT"] != Missing {
		t.Fatalf("committed a partial environment file: %+v", c)
	}
}
