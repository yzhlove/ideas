package task

import "slices"

var stateTransitionMap = map[State][]State{
	Pending:   []State{Scheduled},
	Scheduled: []State{Scheduled, Running, Failed},
	Running:   []State{Running, Completed, Failed},
	Completed: []State{},
	Failed:    []State{},
}

func Contains(stats []State, state State) bool {
	return slices.Contains(stats, state)
}

func ValidStateTransition(src, dst State) bool {
	return slices.Contains(stateTransitionMap[src], dst)
}
