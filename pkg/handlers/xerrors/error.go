package xerrors

import (
	"errors"
	"fmt"
)

var EmptyError = Error{}

type Error struct {
	Context  string  `json:"context,omitempty"`
	Type     string  `json:"type,omitempty"`
	Code     string  `json:"code,omitempty"`
	Reason   string  `json:"reason"`
	Errors   []Error `json:"errors,omitempty"`
	template string
	err      error
}

func (e Error) Error() string {
	if e.err == nil {
		return e.Reason
	}

	return e.err.Error()
}

func (e Error) Unwrap() error {
	return errors.Unwrap(e.err)
}

func (e Error) Is(target error) bool {
	if target == nil {
		return false
	}

	targetError, ok := target.(Error)
	if !ok && errors.Is(e, target) {
		return true
	}

	if ok && e.Equals(targetError) {
		return true
	}

	for _, innerErr := range e.Errors {
		if innerErr.Is(target) {
			return true
		}
	}

	return false
}

func (e Error) Equals(target Error) bool {
	return target.Context == e.Context ||
		target.Type == e.Type ||
		target.Code == e.Code ||
		target.Reason == e.Reason ||
		target.template == e.template
}

func (e Error) Append(errs ...error) Error {
	for _, err := range errs {
		if innerError, ok := err.(Error); ok {
			e.Errors = append(e.Errors, innerError)
			continue
		}

		e.Errors = append(e.Errors, New(WrapError).WithArgs(err))
	}

	return e
}

func (e Error) WithArgs(opts ...any) Error {
	e.err = fmt.Errorf(e.template, opts...)
	e.Reason = e.err.Error()

	return e
}

func (e Error) WithOptions(opts ...OptionFunc) Error {
	for _, applyOpt := range opts {
		applyOpt(&e)
	}

	return e
}
