package regrex_test

import (
	"fmt"
	"regexp"
	"regrex/regrex"
	"testing"
)

func verifyAll(graph regrex.Graph, strs []string) bool {
	for _, str := range strs {
		if !graph.MatchString(str) {
			fmt.Printf("VA: String %s failed check.", str)
			return false
		}
	}
	return true
}

func denyAll(graph regrex.Graph, strs []string) bool {
	for _, str := range strs {
		if graph.MatchString(str) {
			fmt.Printf("DA: String %s passed check.", str)
			return false
		}
	}
	return true
}

func TestGraph(t *testing.T) {
	graph := regrex.Concat(
		regrex.ZeroOrOne(
			regrex.Or(
				regrex.MatchOneExact('a'),
				regrex.MatchOneExact('b'),
			),
		),
		regrex.ZeroOrMore(regrex.MatchOneExact('c')),
	)
	fmt.Println(graph.MatchString("b"))
}

func TestExactExpression(t *testing.T) {
	graph := regrex.GraphFromRegex("Hello!")
	if !graph.MatchString("Hello!") {
		t.Errorf("String should have been matched by the expression")
	}
	fmt.Println()
}

func TestEscaped(t *testing.T) {
	graph := regrex.GraphFromRegex("\\*")
	if !graph.MatchString("*") {
		t.Errorf("String should have been matched by the expression")
	}
	fmt.Println()
}

func TestOrExpression(t *testing.T) {
	graph := regrex.GraphFromRegex("Do|Does")
	if !verifyAll(graph, []string{"Do", "Does"}) {
		t.Errorf("All strings should have been matched by the expression")
	}
}

func TestGroups(t *testing.T) {
	// The (!|\\.|) is questionable, but reasonable.
	// You either match '!', or '.' or you match nothing, which makes sense.
	graph := regrex.GraphFromRegex("(H|h)ello(, | )(W|w)orld(!|\\.|)")
	examples := []string{
		"hello world",
		"hello, world.",
		"Hello, world!",
		"Hello, World!",
		"hello World.",
	}
	if !verifyAll(graph, examples) {
		t.Errorf("All strings should have been matched by the expression")
	}
}
func TestGroupInAGroup(t *testing.T) {
	graph := regrex.GraphFromRegex("((H|h)appy)")
	examples := []string{
		"happy",
		"Happy",
	}
	if !verifyAll(graph, examples) {
		t.Errorf("All strings should have been matched by the expression")
	}
}

func TestPlusQuant(t *testing.T) {
	graph := regrex.GraphFromRegex("a+b")
	validExamples := []string{
		"ab",
		"aaab",
		"aaaaab",
	}
	invalidExamples := []string{
		"b",
		"abb",
		"cb",
	}

	if !verifyAll(graph, validExamples) {
		t.Errorf("All strings should have been matched by the expression")
	}
	if !denyAll(graph, invalidExamples) {
		t.Errorf("All strings should have not been matched by the expression")
	}
}

func TestStarQuant(t *testing.T) {
	graph := regrex.GraphFromRegex("a*b")
	validExamples := []string{
		"b",
		"ab",
		"aaab",
		"aaaaab",
	}
	invalidExamples := []string{
		"abb",
		"cb",
	}

	if !verifyAll(graph, validExamples) {
		t.Errorf("All strings should have been matched by the expression")
	}
	if !denyAll(graph, invalidExamples) {
		t.Errorf("All strings should have not been matched by the expression")
	}
}

func TestQuestionmarkQuant(t *testing.T) {
	graph := regrex.GraphFromRegex("a?b")
	validExamples := []string{
		"b",
		"ab",
	}
	invalidExamples := []string{
		"abb",
		"cb",
		"aaab",
		"aaaaab",
	}

	if !verifyAll(graph, validExamples) {
		t.Errorf("All strings should have been matched by the expression")
	}
	if !denyAll(graph, invalidExamples) {
		t.Errorf("All strings should have not been matched by the expression")
	}
}

func TestGroupQuant(t *testing.T) {
	graph := regrex.GraphFromRegex("((H|h)appy ?)+")
	validExamples := []string{
		"happy happy happy",
		"happyhappyhappy",
	}
	invalidExamples := []string{
		"happy, happy, happy",
	}

	if !verifyAll(graph, validExamples) {
		t.Errorf("All strings should have been matched by the expression")
	}
	if !denyAll(graph, invalidExamples) {
		t.Errorf("All strings should have not been matched by the expression")
	}
}

func TestSimpleSet(t *testing.T) {
	graph := regrex.GraphFromRegex("[a-z]")
	validExamples := []string{
		"a",
		"q",
		"j",
		"u",
		"z",
	}
	invalidExamples := []string{
		"A",
		"R",
		"N",
		"O",
		"L",
		"D",
	}

	if !verifyAll(graph, validExamples) {
		t.Errorf("All strings should have been matched by the expression")
	}
	if !denyAll(graph, invalidExamples) {
		t.Errorf("All strings should have not been matched by the expression")
	}
}

func TestNegatedSimpleSet(t *testing.T) {
	graph := regrex.GraphFromRegex("[^a-z]")
	validExamples := []string{
		"A",
		"R",
		"N",
		"O",
		"L",
		"D",
		"0",
		".",
	}
	invalidExamples := []string{
		"a",
		"q",
		"j",
		"u",
		"z",
	}

	if !verifyAll(graph, validExamples) {
		t.Errorf("All strings should have been matched by the expression")
	}
	if !denyAll(graph, invalidExamples) {
		t.Errorf("All strings should have not been matched by the expression")
	}
}

func TestQuantInCurlies1(t *testing.T) {
	graph := regrex.GraphFromRegex("a{,2}")
	validExamples := []string{
		"",
		"a",
		"aa",
	}
	invalidExamples := []string{
		"A",
		"aaa",
	}

	if !verifyAll(graph, validExamples) {
		t.Errorf("All strings should have been matched by the expression")
	}
	if !denyAll(graph, invalidExamples) {
		t.Errorf("All strings should have not been matched by the expression")
	}
}

func TestQuantInCurlies2(t *testing.T) {
	graph := regrex.GraphFromRegex("a{1,2}")
	validExamples := []string{
		"a",
		"aa",
	}
	invalidExamples := []string{
		"aaa",
		"aaaaaaa",
	}

	if !verifyAll(graph, validExamples) {
		t.Errorf("All strings should have been matched by the expression")
	}
	if !denyAll(graph, invalidExamples) {
		t.Errorf("All strings should have not been matched by the expression")
	}
}

func TestQuantInCurlies3(t *testing.T) {
	graph := regrex.GraphFromRegex("a{2,4}")
	validExamples := []string{
		"aa",
		"aaa",
		"aaaa",
	}
	invalidExamples := []string{
		"",
		"a",
		"aaaaa",
		"aaaaaaaaaaa",
	}

	if !verifyAll(graph, validExamples) {
		t.Errorf("All strings should have been matched by the expression")
	}
	if !denyAll(graph, invalidExamples) {
		t.Errorf("All strings should have not been matched by the expression")
	}
}

func TestQuantInCurlies4(t *testing.T) {
	graph := regrex.GraphFromRegex("(uhm){2,4}")
	validExamples := []string{
		"uhmuhm",
		"uhmuhmuhm",
		"uhmuhmuhmuhm",
	}
	invalidExamples := []string{
		"uh",
		"uhm",
		"uhmuhmuhmuhmuhm",
		"uhmuhmuhmuhmuhmuhm",
	}

	if !verifyAll(graph, validExamples) {
		t.Errorf("All strings should have been matched by the expression")
	}
	if !denyAll(graph, invalidExamples) {
		t.Errorf("All strings should have not been matched by the expression")
	}
}

func TestInvalidQuantInCurlies1(t *testing.T) {
	graph := regrex.GraphFromRegex("a{,.2}")
	validExamples := []string{
		"a{,.2}",
	}
	invalidExamples := []string{
		"a",
		"aa",
		"aaa",
	}

	if !verifyAll(graph, validExamples) {
		t.Errorf("All strings should have been matched by the expression")
	}
	if !denyAll(graph, invalidExamples) {
		t.Errorf("All strings should have not been matched by the expression")
	}
}

func TestInvalidQuantInCurlies2(t *testing.T) {
	graph := regrex.GraphFromRegex("a{-0,9}")
	validExamples := []string{
		"a{-0,9}",
	}
	invalidExamples := []string{
		"a",
		"aa",
		"aaa",
	}

	if !verifyAll(graph, validExamples) {
		t.Errorf("All strings should have been matched by the expression")
	}
	if !denyAll(graph, invalidExamples) {
		t.Errorf("All strings should have not been matched by the expression")
	}
}

// TODO: more such tests
func TestEscapeASCIIHex(t *testing.T) {
	graph := regrex.GraphFromRegex("\\x61")
	validExamples := []string{
		"a",
	}
	invalidExamples := []string{
		"b",
		"c",
	}

	if !verifyAll(graph, validExamples) {
		t.Errorf("All strings should have been matched by the expression")
	}
	if !denyAll(graph, invalidExamples) {
		t.Errorf("All strings should have not been matched by the expression")
	}
}

// TODO: more such tests
func TestEscapeUnicodeHex(t *testing.T) {
	graph := regrex.GraphFromRegex("\\u0061")
	validExamples := []string{
		"a",
	}
	invalidExamples := []string{
		"b",
		"c",
	}

	if !verifyAll(graph, validExamples) {
		t.Errorf("All strings should have been matched by the expression")
	}
	if !denyAll(graph, invalidExamples) {
		t.Errorf("All strings should have not been matched by the expression")
	}
}

func TestNonCapturingGroup(t *testing.T) {
	graph := regrex.GraphFromRegex(`(?:non-capturing)\1`)
	validExamples := []string{
		`non-capturing1`,
	}
	invalidExamples := []string{
		`non-capturingnon-capturing`,
		`non-capturing`,
	}

	if !verifyAll(graph, validExamples) {
		t.Errorf("All strings should have been matched by the expression")
	}
	if !denyAll(graph, invalidExamples) {
		t.Errorf("All strings should have not been matched by the expression")
	}
}

func TestCapturingGroup(t *testing.T) {
	graph := regrex.GraphFromRegex(`(capturing)\1`)
	validExamples := []string{
		`capturingcapturing`,
	}
	invalidExamples := []string{
		`capturing`,
		`capturing1`,
	}

	if !verifyAll(graph, validExamples) {
		t.Errorf("All strings should have been matched by the expression")
	}
	if !denyAll(graph, invalidExamples) {
		t.Errorf("All strings should have not been matched by the expression")
	}
}
func TestEmailRegex1(t *testing.T) {
	graph := regrex.GraphFromRegex(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
	validExamples := []string{
		"example@example.com",
	}
	invalidExamples := []string{}

	if !verifyAll(graph, validExamples) {
		t.Errorf("All strings should have been matched by the expression")
	}
	if !denyAll(graph, invalidExamples) {
		t.Errorf("All strings should have not been matched by the expression")
	}
}

func TestEmailRegex2(t *testing.T) {
	graph := regrex.GraphFromRegex("[a-z0-9!#$%&'*+/=?^_`{|}~-]+(?:\\.[a-z0-9!#$%&'*+/=?^_`{|}~-]+)*@(?:[a-z0-9](?:[a-z0-9-]*[a-z0-9])?\\.)+[a-z0-9](?:[a-z0-9-]*[a-z0-9])?")
	validExamples := []string{
		"example@example.com",
	}
	invalidExamples := []string{}

	if !verifyAll(graph, validExamples) {
		t.Errorf("All strings should have been matched by the expression")
	}
	if !denyAll(graph, invalidExamples) {
		t.Errorf("All strings should have not been matched by the expression")
	}
}

func BenchmarkCustomEmail(b *testing.B) {
	graph := regrex.GraphFromRegex("[a-z0-9!#$%&'*+/=?^_`{|}~-]+(?:\\.[a-z0-9!#$%&'*+/=?^_`{|}~-]+)*@(?:[a-z0-9](?:[a-z0-9-]*[a-z0-9])?\\.)+[a-z0-9](?:[a-z0-9-]*[a-z0-9])?")
	for b.Loop() {
		graph.MatchString("example@example.com")
	}
	b.ReportAllocs()
}

func BenchmarkDefaultEmail(b *testing.B) {
	regex, err := regexp.Compile("[a-z0-9!#$%&'*+/=?^_`{|}~-]+(?:\\.[a-z0-9!#$%&'*+/=?^_`{|}~-]+)*@(?:[a-z0-9](?:[a-z0-9-]*[a-z0-9])?\\.)+[a-z0-9](?:[a-z0-9-]*[a-z0-9])?")
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		regex.MatchString("example@example.com")
	}
	b.ReportAllocs()
}
