package regrex_test

import (
	"regrex/regrex"
	"testing"
)

func TestDoesExactMatch(t *testing.T) {
	str := "abc"
	automata := regrex.NewAutomata(str)
	automata.PrintAutomata()
	if !automata.MatchString(str) {
		t.Errorf("Automata should have matched the string \"%s\" to itself", str)
	}
}

func TestDoesExactNonMatch(t *testing.T) {
	expr := "abc"
	str := "abcd"
	automata := regrex.NewAutomata(expr)
	automata.PrintAutomata()
	if automata.MatchString(str) {
		t.Errorf("Automata shouldn't have matched the string \"%s\" with \"%s\"", expr, str)
	}
}

func TestDoesExactWildcardMatch(t *testing.T) {
	expr := "..cd"
	str := "abcd"
	automata := regrex.NewAutomata(expr)
	automata.PrintAutomata()
	if !automata.MatchString(str) {
		t.Errorf("Automata should have matched the string \"%s\" with \"%s\"", expr, str)
	}
}

func TestEscapeWildcard(t *testing.T) {
	expr := `\.cd`
	str := `.cd`
	automata := regrex.NewAutomata(expr)
	automata.PrintAutomata()
	if !automata.MatchString(str) {
		t.Errorf("Automata should have matched the string \"%s\" with \"%s\"", expr, str)
	}
}

func TestScopedOr(t *testing.T) {
	expr := `loooong teeeext|c.|0\.1|not failing anymore`
	strings := []string{`loooong teeeext`, `cg`, `0.1`, `not failing anymore`}
	automata := regrex.NewAutomata(expr)
	automata.PrintAutomata()
	for _, str := range strings {
		if !automata.MatchString(str) {
			t.Errorf("Automata should have matched the string \"%s\" with \"%s\"", expr, str)
		}
	}
}
