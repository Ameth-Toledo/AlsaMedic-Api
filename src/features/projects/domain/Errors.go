package domain

import "errors"

var (
	ErrProjectNotFound       = errors.New("project not found")
	ErrProjectNameTaken      = errors.New("project name already exists")
	ErrProjectClientNotFound = errors.New("project client not found")
)
