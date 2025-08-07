package regrex

import (
	"fmt"
	"strconv"
	"strings"
)

type Node struct {
	uid int
}

var nextId = 0

func genNode() *Node {
	newNode := &Node{nextId}
	nextId++
	return newNode
}

type NodeSet map[*Node]struct{}

func (set *NodeSet) add(values ...*Node) {
	for _, value := range values {
		(*set)[value] = struct{}{}
	}
}

func (set *NodeSet) join(other NodeSet) {
	for value := range other {
		(*set)[value] = struct{}{}
	}
}

func (set *NodeSet) remove(value *Node) {
	delete(*set, value)
}

func (set *NodeSet) contains(value *Node) bool {
	_, ok := (*set)[value]
	return ok
}

type matchRule func(char rune) bool

type Edge struct {
	start *Node
	end   *Node
	rule  matchRule
}

type Graph struct {
	start *Node
	end   *Node
	edges []Edge
}

func EmptyGraph() Graph {
	start := genNode()
	end := genNode()
	graph := Graph{
		start: start,
		end:   end,
		edges: []Edge{
			{
				start: start,
				end:   end,
				rule:  nil,
			},
		},
	}
	return graph
}

func Copy(a Graph) Graph {
	// Collect all nodes
	nodes := NodeSet{}
	nodes.add(a.start, a.end)
	for _, edge := range a.edges {
		nodes.add(edge.start, edge.end)
	}

	// Map those nodes to copies
	nodeRemap := map[*Node]*Node{}
	for node := range nodes {
		nodeRemap[node] = genNode()
	}

	// Make a new graph, where start and end nodes are remapped
	result := Graph{
		start: nodeRemap[a.start],
		end:   nodeRemap[a.end],
	}

	// Remap all edges' nodes and add them
	for _, edge := range a.edges {
		result.edges = append(result.edges,
			Edge{
				start: nodeRemap[edge.start],
				end:   nodeRemap[edge.end],
				rule:  edge.rule,
			},
		)
	}

	return result
}

func Concat(a, b Graph) Graph {
	result := Graph{
		start: a.start,
		end:   b.end,
		edges: append(a.edges, Edge{start: a.end, end: b.start, rule: nil}),
	}

	result.edges = append(result.edges, b.edges...)
	return result
}

func Or(a, b Graph) Graph {
	start := genNode()
	end := genNode()
	result := Graph{
		start: start,
		end:   end,
		edges: []Edge{},
	}
	// Split
	result.edges = append(result.edges, Edge{
		start: start,
		end:   a.start,
		rule:  nil,
	})
	result.edges = append(result.edges, Edge{
		start: start,
		end:   b.start,
		rule:  nil,
	})

	// In-between
	result.edges = append(result.edges, a.edges...)
	result.edges = append(result.edges, b.edges...)
	// Merge
	result.edges = append(result.edges, Edge{
		start: a.end,
		end:   end,
		rule:  nil,
	})
	result.edges = append(result.edges, Edge{
		start: b.end,
		end:   end,
		rule:  nil,
	})
	return result
}

// Same as '+' in regex
func OneOrMore(a Graph) Graph {
	result := Graph{
		start: a.start,
		end:   a.end,
		edges: a.edges,
	}
	result.edges = append(result.edges, Edge{
		start: a.end,
		end:   a.start,
		rule:  nil,
	})
	return result
}

// Same as '*' in regex
func ZeroOrMore(a Graph) Graph {
	// Prevents epsilon traversal being stuck in a loop
	end := genNode()
	result := Graph{
		start: a.start,
		end:   end,
		edges: a.edges,
	}
	result.edges = append(result.edges, Edge{
		start: a.end,
		end:   end,
		rule:  nil,
	})
	result.edges = append(result.edges, Edge{
		start: a.end,
		end:   a.start,
		rule:  nil,
	})
	result.edges = append(result.edges, Edge{
		start: a.start,
		end:   end,
		rule:  nil,
	})
	return result
}

// Same as '?' in regex
func ZeroOrOne(a Graph) Graph {
	result := Graph{
		start: a.start,
		end:   a.end,
		edges: a.edges,
	}
	result.edges = append(result.edges, Edge{
		start: a.start,
		end:   a.end,
		rule:  nil,
	})
	return result
}

// atMost == -1 means that as much characters will be matched as possible
func ApplyRangeQuant(a Graph, atLeast, atMost int) Graph {
	if atLeast == 0 && atMost == 0 {
		return EmptyGraph()
	} else if atLeast == 0 && atMost == 1 {
		return ZeroOrOne(a)
	} else if atLeast == 0 && atMost == -1 {
		return ZeroOrMore(a)
	} else if atLeast == 1 && atMost == -1 {
		return OneOrMore(a)
	}

	result := EmptyGraph()
	for range atLeast {
		result = Concat(result, Copy(a))
	}
	if atMost == -1 {
		result = Concat(result, ZeroOrMore(Copy(a)))
	} else {
		// A bit complicated here, so quick explanation:
		// `end` - the last node in the result
		// `skippable` - graph out of `a`, that allows skipping to the `end` from it's start
		// Effectively, it is similar as applying ZeroOrOne to each node, but
		// the whole remainder of the graph is skipped instead of the quantified part of it
		end := genNode()
		for range atMost - atLeast {
			skippable := Copy(a)
			skippable.edges = append(skippable.edges, Edge{
				start: skippable.start,
				end:   end,
				rule:  nil,
			})
			result = Concat(result, skippable)
		}
		result.edges = append(result.edges, Edge{
			start: result.end,
			end:   end,
			rule:  nil,
		})
		result.end = end
	}
	return result
}

func MatchOneByRule(rule matchRule) Graph {
	start := genNode()
	end := genNode()
	return Graph{
		start: start,
		end:   end,
		edges: []Edge{
			{
				start: start,
				end:   end,
				rule:  rule,
			},
		},
	}
}

func MatchOneAny() Graph {
	return MatchOneByRule(func(char rune) bool { return true })
}

func MatchOneExact(char rune) Graph {
	return MatchOneByRule(func(other rune) bool { return other == char })
}

func (graph *Graph) MatchString(str string) bool {
	activeStates := graph.traverseEpsilon(graph.start)
	for _, char := range str {
		newActiveStates := NodeSet{}
		for state := range graph.matchRules(activeStates, char) {
			newActiveStates.join(graph.traverseEpsilon(state))
		}
		activeStates = newActiveStates
	}
	return activeStates.contains(graph.end)
}

func (graph *Graph) matchRules(forStates NodeSet, char rune) NodeSet {
	result := NodeSet{}
	for state := range forStates {
		for _, edge := range graph.edges {
			if edge.start != state {
				continue
			}

			if edge.rule != nil && edge.rule(char) {
				result.add(edge.end)
			}
		}
	}
	return result
}

func (graph *Graph) traverseEpsilon(start *Node) NodeSet {
	result := NodeSet{}
	result.add(start)
	for _, edge := range graph.edges {
		if edge.start != start {
			continue
		}

		if edge.rule == nil {
			result.join(graph.traverseEpsilon(edge.end))
		}
	}
	return result
}

func ParseCharacterSet(str string) Graph {
	// Set always fails to match any character if it's empty
	if len(str) == 0 {
		return MatchOneByRule(func(char rune) bool { return false })
	}

	type CharRange struct {
		from rune
		to   rune
	}
	isIn := func(charRange CharRange, char rune) bool {
		return char >= charRange.from && char <= charRange.to
	}

	charSet := []rune(str)
	negated := str[0] == '^'
	ranges := []CharRange{}
	initialSet := str // For debugging / errors

	startsWithRange := func(runeStr []rune) bool {
		return len(runeStr) >= 3 && runeStr[1] == '-'
	}

	for len(charSet) > 0 {
		if startsWithRange(charSet) {
			from := charSet[0]
			to := charSet[2]
			if from > to {
				// TODO: return a error instead of panic (should probably do the same for the rest of the code)
				panic(fmt.Sprintf("Charset [%s] contains invalid range %c-%c, because code of the first character is bigger than code of the second",
					initialSet, from, to))
			}
			ranges = append(ranges, CharRange{from, to})
			if len(str) == 3 {
				charSet = []rune{}
			} else {
				charSet = charSet[3:]
			}
		} else {
			ranges = append(ranges, CharRange{charSet[0], charSet[0]})
			charSet = charSet[1:]
		}
	}

	var rule matchRule = func(char rune) bool {
		matched := false
		for _, charRange := range ranges {
			if isIn(charRange, char) {
				matched = true
				break
			}
		}
		// xor with negated, to invert match result (i.e. if matched (true), but set is negated (true), result is false)
		matched = matched != negated
		return matched
	}

	return MatchOneByRule(rule)
}

// TODO: de-clutter and split the code into functions
func GraphFromRegex(regex string) Graph {
	branches := []Graph{}
	graphSequence := []Graph{}
	captureGroups := []Graph{}

	collapseSequence := func(graphSequence []Graph) Graph {
		result := EmptyGraph()
		for _, graph := range graphSequence {
			result = Concat(result, graph)
		}
		return result
	}

	// TODO: rework the loop to only use rune list, i.e. pre-convert regex into rune list
	runeRegex := []rune(regex)
	for index := 0; index < len(runeRegex); index++ {
		char := runeRegex[index]
		switch char {
		case '\\':
			if index == len(runeRegex)-1 {
				panic(fmt.Sprintf("Dangling backslash at %d", index))
			}

			// TODO: special characters (e.g. \t), character classes (e.g. \w, \s)

			index++
			localIndex := index
			nextChar := runeRegex[localIndex]
			isDigitChar := func(char rune) bool {
				return char >= '0' && char <= '9'
			}
			isHexChar := func(char rune) bool {
				return char >= '0' && char <= '9' ||
					char >= 'a' && char <= 'f' ||
					char >= 'A' && char <= 'F'
			}

			if nextChar == 'x' {
				hexStr := []rune{}
				// lookahead 2 chars
				for i := localIndex + 1; i < len(runeRegex) && i-localIndex-1 < 2; i++ {
					if !isHexChar(runeRegex[i]) {
						break
					}
					hexStr = append(hexStr, runeRegex[i])
				}
				localIndex += len(hexStr)

				if len(hexStr) == 0 {
					graphSequence = append(graphSequence, MatchOneExact('\x00'))
					continue
				}

				// Will fit into rune, because bitSize == 8
				value, err := strconv.ParseUint(string(hexStr), 16, 8)
				if err != nil {
					panic(fmt.Sprintf("Could not parse hex value for escaped ASCII character at %d: %v", index, err))
				}
				graphSequence = append(graphSequence, MatchOneExact(rune(value)))
				index = localIndex

			} else if nextChar == 'u' {
				hexStr := []rune{}
				// lookahead 4 chars
				for i := localIndex + 1; i < len(runeRegex) && i-localIndex-1 < 4; i++ {
					if !isHexChar(runeRegex[i]) {
						break
					}
					hexStr = append(hexStr, runeRegex[i])
				}
				if len(hexStr) != 4 {
					graphSequence = append(graphSequence, MatchOneExact(nextChar))
					continue
				}
				localIndex += len(hexStr)

				// Will fit into rune, because bitSize == 16
				value, err := strconv.ParseUint(string(hexStr), 16, 16)
				if err != nil {
					panic(fmt.Sprintf("Could not parse hex value for escaped ASCII character at %d: %v", index, err))
				}
				graphSequence = append(graphSequence, MatchOneExact(rune(value)))
				index = localIndex

			} else if isDigitChar(nextChar) {
				digitsAmount := 1
				for _, char := range runeRegex[localIndex+1:] {
					if !isDigitChar(char) {
						break
					}
					digitsAmount++
				}
				numStr := string(runeRegex[localIndex : localIndex+digitsAmount])
				captureGroupRefUint, err := strconv.ParseUint(numStr, 10, 31)
				captureGroupRef := int(captureGroupRefUint) - 1 // Correct for 1.. indexing
				if err != nil || len(captureGroups) <= captureGroupRef {
					graphSequence = append(graphSequence, MatchOneExact(runeRegex[localIndex]))
					continue
				}
				graphSequence = append(graphSequence, Copy(captureGroups[captureGroupRef]))

				localIndex += digitsAmount - 1
				index = localIndex

			} else {
				graphSequence = append(graphSequence, MatchOneExact(runeRegex[localIndex]))
			}

		case '|':
			branches = append(branches, collapseSequence(graphSequence))
			graphSequence = []Graph{}

		case '(':
			// TODO: maybe rework this to use string indexing instead of using offsets, which can get confusing
			// TODO: non-capturing groups, backreferences

			isCapturing := true
			if len(runeRegex)-index > 3 && string(runeRegex[index+1:index+3]) == "?:" {
				isCapturing = false
			}

			groupEndOffset := strings.Index(regex[index:], ")")
			if groupEndOffset == -1 {
				fmt.Printf("%s\n", regex[index-5:])
				panic(fmt.Sprintf("Non-closed group parenthesis at %d", index))
			}

			// Prevent from early-closing (i.e. group in a group)
			for {
				innerOpenParenCount :=
					strings.Count(regex[index+1:index+groupEndOffset], "(") - strings.Count(regex[index:index+groupEndOffset], "\\(")
				innerClosedParenCount :=
					strings.Count(regex[index+1:index+groupEndOffset], ")") - strings.Count(regex[index:index+groupEndOffset], "\\)")

				if innerOpenParenCount == innerClosedParenCount {
					break
				}

				newOffset := strings.Index(regex[index+groupEndOffset+1:], ")") + 1 // + 1 to compensate for search 1 char after groupEnd
				if newOffset == -1 {
					panic(fmt.Sprintf("Non-closed group parenthesis at %d", index))
				}
				groupEndOffset = groupEndOffset + newOffset
			}

			if isCapturing {
				group := GraphFromRegex(regex[index+1 : index+groupEndOffset])
				captureGroups = append(captureGroups, group)
				graphSequence = append(graphSequence, group)
			} else {
				// skip non-captured group syntax
				group := GraphFromRegex(regex[index+3 : index+groupEndOffset])
				graphSequence = append(graphSequence, group)
			}
			index = index + groupEndOffset

		case '[':
			setEndOffset := strings.Index(regex[index:], "]")
			if setEndOffset == -1 {
				panic(fmt.Sprintf("Non-closed set bracket at %d", index))
			}
			graphSequence = append(graphSequence, ParseCharacterSet(regex[index+1:index+setEndOffset]))
			// don't forget to skip characters pals
			index = index + setEndOffset

		case '{':
			quantEndOffset := strings.Index(regex[index:], "}")
			if quantEndOffset == -1 {
				graphSequence = append(graphSequence, MatchOneExact(char))
				continue
			}
			quantInner := regex[index+1 : index+quantEndOffset]
			quants := strings.Split(quantInner, ",")
			// Prevent overflow in second for loop
			if len(quants) > 2 {
				graphSequence = append(graphSequence, MatchOneExact(char))
				continue
			}

			// Whitespace is not allowed
			for _, quant := range quants {
				if len(strings.TrimSpace(quant)) != len(quant) {
					graphSequence = append(graphSequence, MatchOneExact(char))
					continue
				}
			}
			quantRange := []int{-1, -1}
			errors := []error{nil, nil}

			if strings.HasPrefix(quants[0], "-") || strings.HasPrefix(quants[1], "-") {
				graphSequence = append(graphSequence, MatchOneExact(char))
				continue
			}

			if quants[0] != "" {
				quantRange[0], errors[0] = strconv.Atoi(quants[0])
			} else {
				// Makes {,x}, where x is an unsigned int, a valid syntax, equivalent to {0,x}
				quantRange[0] = 0
			}

			if quants[1] != "" {
				quantRange[1], errors[1] = strconv.Atoi(quants[1])
			}

			// If failed to parse any of the numbers
			if errors[0] != nil || errors[1] != nil {
				graphSequence = append(graphSequence, MatchOneExact(char))
				continue
			}
			// If has only one number, we need to do an exact match -> make second quantifier equal to first
			// basically logically convert {1} into {1,1}, which is the same thing
			if len(quants) == 1 {
				quantRange[1] = quantRange[0]
			}

			if quantRange[0] > quantRange[1] && quantRange[1] != -1 {
				panic(fmt.Sprintf("Invalid range of {%d,%d} for a quantifier at %d: first value is bigger than second", quantRange[0], quantRange[1], index))
			}

			graphSequence[len(graphSequence)-1] =
				ApplyRangeQuant(graphSequence[len(graphSequence)-1], quantRange[0], quantRange[1])

			// yep, forgot again :P
			index = index + quantEndOffset

		case '+', '*', '?':
			if len(graphSequence) == 0 {
				panic(fmt.Sprintf("No valid sequence to apply quantifier '%c' at %d to", char, index))
			}
			switch char {
			case '+':
				graphSequence[len(graphSequence)-1] = OneOrMore(graphSequence[len(graphSequence)-1])
			case '*':
				graphSequence[len(graphSequence)-1] = ZeroOrMore(graphSequence[len(graphSequence)-1])
			case '?':
				graphSequence[len(graphSequence)-1] = ZeroOrOne(graphSequence[len(graphSequence)-1])
			}

		case '.':
			graphSequence = append(graphSequence, MatchOneAny())
		default:
			graphSequence = append(graphSequence, MatchOneExact(char))
		}
	}

	result := collapseSequence(graphSequence)
	for _, branch := range branches {
		result = Or(result, branch)
	}
	return result
}
