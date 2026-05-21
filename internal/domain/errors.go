package domain

import "errors"

var (
	ErrNotFound         = errors.New("not found")
	ErrConflict         = errors.New("conflict")
	ErrBadRequest       = errors.New("bad request")
	ErrDuplicateName    = errors.New("department with this name already exists in the same parent")
	ErrSelfParent       = errors.New("department cannot be its own parent")
	ErrCyclicTree       = errors.New("cannot move department: would create a cycle")
	ErrMissingReassign  = errors.New("reassign_to_department_id is required when mode=reassign")
)
