package errors

import "errors"

var (
	ErrSkripsiNotFound = errors.New("Skripsi not found")
	ErrSkripsiExists   = errors.New("Skripsi already exists")
	ErrTitleExists     = errors.New("Title already exists")
	ErrLocationExists  = errors.New("Location is already occupied")
)

var SkripsiErrors = []error{
	ErrSkripsiNotFound,
	ErrSkripsiExists,
	ErrTitleExists,
	ErrLocationExists,
}
