package expense

import (
	"fmt"
)

type ErrorKind int

const (
	ErrKindUnknown ErrorKind = iota
	ErrKindEmptyLine
	ErrKindNoAmount
	ErrKindNoDescription
	ErrKindInsufficientParams
)

func (k ErrorKind) String() string {
	switch k {
	case ErrKindEmptyLine:
		return "línea vacía"
	case ErrKindNoAmount:
		return "no se detectó un monto valido"
	case ErrKindNoDescription:
		return "falta descripción"
	case ErrKindInsufficientParams:
		return "insuficientes parametros"
	default:
		return "error de formato desconocido"
	}
}

type ParseError struct {
	Kind  ErrorKind
	Input string
	Cause error
}

func (e *ParseError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("parse error en %q: %s (causa interna: %v)", e.Input, e.Kind, e.Cause)
	}
	return fmt.Sprintf("parse error en %q: %s", e.Input, e.Kind)
}

func (e *ParseError) Unwrap() error {
	return e.Cause
}
