package domain

import "errors"

var (
	// ErrNotFound indicates that the requested entity does not exist.
	ErrNotFound = errors.New("entity not found")

	// ErrInvalidInput indicates that the provided input is invalid.
	ErrInvalidInput = errors.New("invalid input")

	// ErrConflict indicates that the operation conflicts with the current entity state.
	ErrConflict = errors.New("entity conflict")
)
