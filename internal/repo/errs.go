package repo

import "errors"

var (
	AlreadyExists = errors.New("already exists")
	ZeroLen       = errors.New("zero len")
)
