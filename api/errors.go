package api

import "net/http"

type Error struct {
	Code         int    `json:"code"`
	ErrorMessage string `json:"errorMessage"`
}

func (e Error) Error() string {
	return e.ErrorMessage
}

func NewError(code int, msg string) Error {
	return Error{
		Code:         code,
		ErrorMessage: msg,
	}
}

func ErrInvalidID() Error {
	return Error{
		Code:         http.StatusBadRequest,
		ErrorMessage: "Invalid ID provided",
	}
}

func ErrBadRequest() Error {
	return Error{
		Code:         http.StatusBadRequest,
		ErrorMessage: "Bad request",
	}
}

func ErrNotFound() Error {
	return Error{
		Code:         http.StatusNotFound,
		ErrorMessage: "Resource not found",
	}
}

func ErrUnauthorized() Error {
	return Error{
		Code:         http.StatusUnauthorized,
		ErrorMessage: "Unauthorized access",
	}
}
