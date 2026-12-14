package task

import "errors"

var (
	ErrTaskNotFound   = errors.New("task not found")
	ErrCmdRepository  = errors.New("unable to command repository")
	ErrQueryRepositor = errors.New("unable to query repository")
)
