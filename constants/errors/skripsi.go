package errors

import "errors"

var (
	ErrSkripsiNotFound = errors.New("Skripsi not found")
	ErrSkripsiExists   = errors.New("Skripsi already exists")
)

var SkripsiErrors = []error{
	ErrSkripsiNotFound,
	ErrSkripsiExists,
}
