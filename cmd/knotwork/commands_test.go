package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMatch(t *testing.T) {
	try(t, []use{
		{`match (\w+)@(\w+) ada@example`, 0, "group 2"},
		{"match b abc -format json", 0, `"from": 1`},
		{"match q abc", 1, "0 matches"},
		{"match -flags i B abc", 0, "1 match,"},
		{"match -- -a x-a", 0, "1-3"},
		{"match -use ipv4 192.0.2.1", 0, "0-9"},
		{"match -use nothing x", 1, "the library has no pattern"},
		{"match (a x", 1, "never closed"},
		{"match", 1, "the pattern is missing"},
		{"match a b c", 1, "too much"},
		{"match -most 0 a b", 1, "at least 1"},
		{"match -limit 50 (a+)+b aaaaaaaaaaaaaaaa", 1, "stopped"},
		{"match -format xml a b", 2, "not table"},
		{"match -file no-such-file a", 1, "no-such-file"},
	})
	file := filepath.Join(t.TempDir(), "text")
	if err := os.WriteFile(file, []byte("one two"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, out, stderr := call("match", "-file", file, "two"); code != 0 {
		t.Error(out, stderr)
	}
}

func TestTraceCommand(t *testing.T) {
	try(t, []use{{"trace a+b aac", 0, "went back"}, {"trace -steps 2 a+b aac", 0, "only the first 2 of"}, {"trace -from 9 a b", 1, "-from"}, {"trace -steps 0 a b", 1, "-steps"}})
}

func TestReplaceCommand(t *testing.T) {
	try(t, []use{{`replace (\w+)~(\w+) $2~$1 one~two`, 0, "two one\n"}, {"replace a", 1, "template"}, {"replace a $1 a", 1, "no group 1"}})
}

func TestExplainCommand(t *testing.T) {
	try(t, []use{{`explain \d{4}`, 0, "a digit, exactly 4 times"}, {"explain -examples 0 a", 0, "MEANING"}, {"explain -examples 101 a", 1, "0 to 100"}, {"explain a b", 1, "too much"}})
}

func TestCheckCommand(t *testing.T) {
	try(t, []use{{"check ^(a+)+$", 1, "KW101"}, {"check ^a$", 0, "No text was found"}, {"check ab{1}", 0, "KW401"}, {"check -strict ab{1}", 1, "KW401"}, {"check -use e-mail", 0, "No text"}})
}

func TestPortCommand(t *testing.T) {
	try(t, []use{{"port (?<a>b)", 0, "Python re"}, {"port -to python (?<a>b)", 0, "(?P<a>b)"}, {"port -to go a(?=b)", 1, "not possible"}, {"port -to perl a", 1, "no engine"}})
}

func TestCompareCommand(t *testing.T) {
	try(t, []use{{`compare \d+ [0-9]+ x`, 0, "No difference"}, {"compare a|ab ab|a", 1, `"ab"`}, {"compare a", 1, "second pattern is missing"}, {"compare a (", 1, "the second pattern: "}, {"compare -tries -1 a b", 1, "-tries"}})
}

func TestTestCommand(t *testing.T) {
	dir := t.TempDir()
	good, bad := filepath.Join(dir, "good.json"), filepath.Join(dir, "bad.json")
	for name, data := range map[string]string{good: `{"tests":[{"name":"n","pattern":"a","match":["a"]}]}`, bad: `{"tests":[{"name":"n","pattern":"a","match":["b"]}]}`} {
		if err := os.WriteFile(name, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for name, want := range map[string]int{good: 0, bad: 1, filepath.Join(dir, "gone"): 1} {
		if code, out, stderr := call("test", name); code != want {
			t.Errorf("%s: %d %s%s", name, code, out, stderr)
		}
	}
}

func TestLists(t *testing.T) {
	try(t, []use{{"library", 0, "ipv4"}, {"library uuid -format json", 0, `"name": "uuid"`}, {"library no", 1, "no pattern"}, {"rules", 0, "KW405"}, {"rules KW101", 0, "found in"}, {"rules KW999", 1, "no rule"}, {"rules a b", 1, "no rule"}})
}
