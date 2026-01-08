package opsocket

import "errors"

var (
	ErrControllerNotFound = errors.New("controller not found")
	ErrBadRequest         = errors.New("bad request")
)
