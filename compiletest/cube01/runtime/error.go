package runtime

import "errors"

var (
	ErrRuntimeUnavailable      = errors.New("runtime: unavailable")
	ErrUnsupported             = errors.New("runtime: unsupported operation")
	ErrImageServiceRequired    = errors.New("runtime: image service is required")
	ErrInvalidImageReference   = errors.New("runtime: invalid image reference")
	ErrInvalidPullPolicy       = errors.New("runtime: invalid pull policy")
	ErrInvalidPullTimeout      = errors.New("runtime: pull timeout cannot be negative")
	ErrInvalidPullConcurrency  = errors.New("runtime: max concurrent pulls cannot be negative")
	ErrImageNotFound           = errors.New("runtime: image not found")
	ErrImagePullFailed         = errors.New("runtime: image pull failed")
	ErrContainerNotFound       = errors.New("runtime: container not found")
	ErrContainerAlreadyExists  = errors.New("runtime: container already exists")
	ErrContainerAlreadyRunning = errors.New("runtime: container already running")
	ErrContainerAlreadyExited  = errors.New("runtime: container already exited")
)
