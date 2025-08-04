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

type EpsilonCondition struct {
}

func (condition EpsilonCondition) doesMatch(char rune) bool {
	panic("EpsilonCondition does not match characters, it marks conditionless rule")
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
	endState     *State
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

func (from *State) branch(condition Condition) *State {
	to := &State{[]Rule{}}

	from.addRule(Rule{
		target:    to,
		condition: condition,
	})
	return to
}

func (state *State) handleEpsilon() *State {
	newState := state.branch(EpsilonCondition{})
	return newState
}

func (state *State) handleWildcardChar() *State {
	newState := state.branch(WildcardCondition{})
	return newState
}

func (state *State) handleDefaultChar(char rune) *State {
	newState := state.branch(CharCondition{char: char})
	return newState
}

func initAutomata() Automata {
	initialState := &State{rules: []Rule{}}
	automata := Automata{}
	automata.states = []*State{initialState}
	automata.activeStates = []*State{initialState}
	automata.startState = initialState
	automata.endState = &State{rules: []Rule{}}
	return automata
}

func NewAutomata(str string) Automata {
	automata := initAutomata()

	groupStart := automata.startState
	groupEnd := automata.endState
	currentState := groupStart.branch(EpsilonCondition{})

	backslash := false
	for _, char := range str {
		if backslash {
			if isSpecial(char) {
				// TODO: Handle specials!
			} else {
				newState := currentState.handleDefaultChar(char)
				automata.appendState(currentState)
				currentState = newState
			}
			backslash = false
			continue
		}
		switch char {
		case '\\':
			backslash = true
		case '.':
			newState := currentState.handleWildcardChar()
			automata.appendState(currentState)
			currentState = newState
		case '|':
			currentState.addRule(Rule{condition: EpsilonCondition{}, target: groupEnd})
			automata.appendState(currentState)
			currentState = groupStart.branch(EpsilonCondition{})
		default:
			newState := currentState.handleDefaultChar(char)
			automata.appendState(currentState)
			currentState = newState
		}
	}
	currentState.addRule(Rule{condition: EpsilonCondition{}, target: groupEnd})
	automata.appendState(currentState)
	automata.setActive(automata.startState)
	return automata
}

func (automata Automata) PrintAutomata() {
	for _, state := range automata.states {
		fmt.Printf("State [%p]:\n", state)
		for _, path := range state.rules {
			switch val := path.condition.(type) {
			case CharCondition:
				fmt.Printf("\tPath -> [%p], cond: '%c'\n", path.target, val.char)
			case WildcardCondition:
				fmt.Printf("\tPath -> [%p], cond: wildcard\n", path.target)
			case EpsilonCondition:
				fmt.Printf("\tPath -> [%p], cond: epsilon\n", path.target)
			}
		}
	}
}

// Pre-pass for epsilon paths, which will be ignored later
func (automata *Automata) handleEpsilon() {
	for index, state := range automata.activeStates {
		if len(state.rules) == 1 {
			switch state.rules[0].condition.(type) {
			case EpsilonCondition:
				automata.activeStates = append(automata.activeStates, state.rules[0].target)
				automata.activeStates = append(automata.activeStates[:index], automata.activeStates[index+1:]...)
				continue
			}
		}
		for _, rule := range state.rules {
			if _, ok := rule.condition.(EpsilonCondition); ok {
				automata.activeStates = append(automata.activeStates, rule.target)
			}
		}
	}
}

func (automata *Automata) handleOne(char rune) {
	newStates := []*State{}

	for _, state := range automata.activeStates {
		for _, rule := range state.rules {
			if _, ok := rule.condition.(EpsilonCondition); ok {
				continue
			}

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
		automata.handleEpsilon()
		automata.handleOne(char)
		// Early return for automata not having any active states
		// (i.e. all previous states' paths failed)
		if len(automata.activeStates) == 0 {
			return false
		}
	}
	// TODO: maybe handle epsilon paths as long as there any?
	// Done to handle possible epsilon path to end node.
	automata.handleEpsilon()
	if len(automata.activeStates) == 1 && automata.activeStates[0] == automata.endState {
		return true
	}
	return false
}
