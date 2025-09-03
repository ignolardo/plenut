package errcode

import (
	"fmt"
	"net/http"
)

type Error struct {
	Code    int      `json:"code"`
	Msg     string   `json:"msg"`
	Details []string `json:"details,omitempty"`
	Status  int      `json:"-"`
}

var codes = map[int]string{}

func NewError(code int, msg string, status int) *Error {
	if _, ok := codes[code]; ok {
		panic(fmt.Sprintf("Error code %d already exists", code))
	}
	codes[code] = msg

	if status == 0 {
		status = http.StatusInternalServerError
	}

	return &Error{
		Code:    code,
		Msg:     msg,
		Details: []string{},
		Status:  status,
	}
}

func (err *Error) Error() string {
	return fmt.Sprintf("Error code %d\nhttps status:%d\ninfo: %s", err.Code, err.Status, err.Msg)
}

func (err *Error) Msgf(args []any) string {
	return fmt.Sprintf(err.Msg, args...)
}

func (err *Error) WithDetails(details ...string) *Error {
	newError := *err
	newError.Details = append(newError.Details, details...)

	return &newError
}
