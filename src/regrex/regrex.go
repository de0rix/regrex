package regrex

import "fmt"

type Condition interface {
	doesMatch(rune) bool
}

type CharCondition struct {
	char rune
}

func (condition CharCondition) doesMatch(char rune) bool {
	return condition.char == char
}

type WildcardCondition struct {
}

func (condition WildcardCondition) doesMatch(char rune) bool {
	return true
}

type Rule struct {
	target    *State
	condition Condition
}

type State struct {
	rules []Rule
}

func (state *State) addRule(rule Rule) {
	state.rules = append(state.rules, rule)
}

type Automata struct {
	states       []*State
	activeStates []*State
	startState   *State
}

func initAutomata() Automata {
	initialState := &State{rules: []Rule{}}
	automata := Automata{}
	automata.states = []*State{initialState}
	automata.activeStates = []*State{initialState}
	automata.startState = initialState
	return automata
}

func NewAutomata(str string) Automata {
	automata := initAutomata()

	backslash := false
	for _, char := range str {
		if backslash {
			if isSpecial(char) {
				// TODO: Handle specials!
			} else {
				automata.handleDefaultChar(char)
				continue
			}
			backslash = false
		}
		switch char {
		case '\\':
			backslash = true
		case '.':
			automata.handleWildcardChar()
		default:
			automata.handleDefaultChar(char)
		}
	}
	automata.setActive(automata.startState)
	return automata
}

// Does it have a different meaning when used with backslash?
func isSpecial(char rune) bool {
	switch char {
	case 'b', 'B', 's', 'S', 'w', 'W', 'n':
		return true
	}

	return false
}

func (automata *Automata) setActive(states ...*State) {
	automata.activeStates = states
}

func (automata *Automata) appendState(state *State) {
	automata.states = append(automata.states, state)
}

func (automata *Automata) handleWildcardChar() {
	newState := &State{[]Rule{}}

	lastState := automata.states[len(automata.states)-1]
	lastState.addRule(Rule{
		target:    newState,
		condition: WildcardCondition{},
	})

	automata.appendState(newState)
}

func (automata *Automata) handleDefaultChar(char rune) {
	newState := &State{[]Rule{}}

	lastState := automata.states[len(automata.states)-1]
	lastState.addRule(Rule{
		target:    newState,
		condition: CharCondition{char: char},
	})

	automata.appendState(newState)
}

func (automata Automata) PrintAutomata() {
	for _, state := range automata.states {
		fmt.Printf("State [%p]:\n", state)
		for _, path := range state.rules {
			if condition, ok := path.condition.(CharCondition); ok {
				fmt.Printf("\tPath -> [%p], cond: '%c'\n", path.target, condition.char)
			}
		}
	}
}

func (automata *Automata) handleOne(char rune) {
	newStates := []*State{}

	for _, state := range automata.activeStates {
		for _, rule := range state.rules {
			if rule.condition.doesMatch(char) {
				newStates = append(newStates, rule.target)
			}
		}
	}
	automata.activeStates = newStates
}

func (automata *Automata) restart() {
	automata.setActive(automata.startState)
}

func (automata Automata) MatchString(str string) bool {
	automata.restart()
	for _, char := range str {
		automata.handleOne(char)
		// Early return for automata not having any active states
		// (i.e. all previous states' paths failed)
		if len(automata.activeStates) == 0 {
			return false
		}
	}
	for _, state := range automata.activeStates {
		// Assume that final state is the state without any rules
		if len(state.rules) == 0 {
			return true
		}
	}
	return false
}
