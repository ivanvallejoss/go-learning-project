package expense

import (
	"strconv"
	"strings"
)

func ParseExpense(input string) (Expense, error) {
	var descripcion string
	// VALIDACION SOBRE EL OBJETO CRUDO
	input = strings.TrimSpace(input)
	if input == "" {
		return Expense{}, &ParseError{
			Kind:  ErrKindEmptyLine,
			Input: input,
			Cause: nil,
		}
	}

	// DESGLOSANDO EL INPUT
	parts := strings.Fields(input)
	monto, posicion, err := getFloatAndPosition(parts)

	if err != nil {
		return Expense{}, &ParseError{
			Kind:  ErrKindNoAmount,
			Input: input,
			Cause: err,
		}
	}

	// CHEQUEO DE CANTIDAD DE ARGUMENTOS PARA FORMAR EL EXPENSE
	if len(parts) < 2 {
		return Expense{}, &ParseError{
			Kind:  ErrKindInsufficientParams,
			Input: input,
			Cause: nil,
		}
	}

	// TOMANDO TODO ARGUMENTO DISTINTO AL MONTO
	if posicion == 0 {
		descripcion = strings.Join(parts[1:], " ")
	} else {
		descripcion = strings.Join(parts[:len(parts)-1], " ")
	}

	// Las firmas coinciden: ambas retornan (Expense, error)
	// Go permite retornar directamente la llamada sin variables intermedias
	return NewExpense(monto, descripcion)
}

func getFloatAndPosition(valStr []string) (float64, int, error) {
	var monto float64
	var err error
	var posicion int
	size := len(valStr)

	if monto, err = strconv.ParseFloat(valStr[0], 64); err == nil {
		// CASO 1: el monto se encuentra al principio
		posicion = 0

	} else if monto, err = strconv.ParseFloat(valStr[size-1], 64); err == nil {
		// CASO 2: el monto se encuentra al final
		posicion = size - 1

	} else {
		// CASO 3: No existe monto, devolvemos error
		return 0, 0, err
	}

	return monto, posicion, nil
}
