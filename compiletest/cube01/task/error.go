package task

import "errors"

var (
	ErrImageRequired        = errors.New("task: image is required")
	ErrInvalidResources     = errors.New("task: resources must be nonnegative and requests must fit nonzero limits")
	ErrNodeIDRequired       = errors.New("task: node ID is required")
	ErrContainerIDRequired  = errors.New("task: container ID is required")
	ErrStopNotRequested     = errors.New("task: stop has not been requested")
	ErrAlreadyInitialized   = errors.New("task: cannot overwrite an existing task")
	ErrIncompleteMetadata   = errors.New("task: incomplete task metadata")
	ErrStoppedTaskCannotRun = errors.New("task: stopped task cannot request running")
)
