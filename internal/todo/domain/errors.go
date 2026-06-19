package domain

import "errors"

var ErrTitleRequired = errors.New("title is required")
var ErrTodoNotFound = errors.New("todo not found")
