package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var (
	ErrEmptyLine             = errors.New("linea vacia")
	ErrNoAmount              = errors.New("no se encontro monto")
	ErrInsuficientParameters = errors.New("debes enviar monto + descripcion. no menos de 2 parametros")
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Uso: go run main.go <texto>")
		return
	}

	texto := strings.Join(os.Args[1:], " ")
	monto, descripcion, err := parseExpense(texto)

	if err != nil {
		fmt.Println("se encontro un error mientras se procesaba el programa: ", err)
	} else {
		fmt.Printf("input recibido: '%s'. desglose post-parseo: monto: '%.2f', descripcion: '%s'", texto, monto, descripcion)
	}

}

func parseExpense(input string) (float64, string, error) {
	var descripcion string

	// VALIDACION INICIAL
	input = strings.TrimSpace(input)
	if input == "" {
		return 0, "", ErrEmptyLine
	}

	parts := strings.Fields(input)
	leng := len(parts)

	monto, posicion, err := getFloatAndPosition(parts)

	if err != nil {
		return 0, "", fmt.Errorf("error intentando hacer la conversion del tipo float: %w", err)
	}

	if leng < 2 {
		return 0, "", ErrInsuficientParameters
	}

	if posicion == 0 {
		descripcion = strings.Join(parts[1:], " ")
	} else {
		descripcion = strings.Join(parts[:leng-1], " ")
	}

	return monto, descripcion, nil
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
		return 0, 0, ErrNoAmount
	}

	return monto, posicion, nil
}
