package user

import "errors"

var ErrNotFound = errors.New("user not found")
var ErrInvalidID = errors.New("id is required")
var ErrInvalidName = errors.New("name is required")
var ErrInvalidEmail = errors.New("email is required")
var ErrEmailAlreadyExists = errors.New("email already exists")
var ErrInvalidPassword = errors.New("password is required")
var ErrInvalidCredentials = errors.New("invalid email or password")
