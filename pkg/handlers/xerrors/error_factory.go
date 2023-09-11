package xerrors

import (
	"fmt"
)

const (
	InternalType     = "Internal"
	ValidationType   = "Validation"
	BusinessRuleType = "BusinessRule"
	NotFoundType     = "NotFound"
	ConflictType     = "Conflict"
)

type OptionFunc func(*Error)

func New(opts ...OptionFunc) Error {
	var err Error
	for _, applyOpt := range opts {
		applyOpt(&err)
	}

	if err.Reason == "" {
		panic("invalid error: empty reason")
	}

	return err
}

func Context(context string) OptionFunc {
	return func(err *Error) {
		err.err = fmt.Errorf(context)
		err.Context = err.Error()
	}
}

func Reason(msg string) OptionFunc {
	return func(err *Error) {
		err.err = fmt.Errorf(msg)
		err.Reason = err.Error()
	}
}

func Template(messageTemplate string) OptionFunc {
	return func(err *Error) {
		err.template = messageTemplate
		err.Reason = messageTemplate
		err.err = fmt.Errorf(messageTemplate)
	}
}

var WrapError = Template("%w")

func Code(code string) OptionFunc {
	return func(err *Error) {
		err.Code = code
	}
}

func withType(t string) OptionFunc {
	return func(err *Error) {
		err.Type = t
	}
}

var (
	Internal     = withType(InternalType)
	Conflict     = withType(ConflictType)
	NotFound     = withType(NotFoundType)
	BusinessRule = withType(BusinessRuleType)
	Validation   = withType(ValidationType)
)
