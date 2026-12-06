// Package aocerr holds the errors that day solvers share, so black-box tests can match them.
package aocerr

import "errors"

var (
	// ErrInvalidInput means the puzzle input does not have the expected format.
	ErrInvalidInput = errors.New("invalid input")
	// ErrNotImplemented means the solver for this part is not written yet.
	ErrNotImplemented = errors.New("not implemented")
)
