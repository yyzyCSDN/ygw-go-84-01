package model

import "errors"

var (
	ErrUnknownGate      = errors.New("unknown gate")
	ErrUnknownHoist     = errors.New("unknown hoist")
	ErrInvalidTransition = errors.New("invalid state transition")
	ErrOverload          = errors.New("hoist overload")
	ErrCloseFailed       = errors.New("gate close failed")
	ErrDriveTimeout      = errors.New("drive timeout")
	ErrRestoreFailed     = errors.New("restore writeback failed")
	ErrLockConflict      = errors.New("interlock conflict")
	ErrFloodTimeout      = errors.New("flood wait timeout")
)
