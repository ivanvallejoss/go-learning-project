package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Reporte struct {
	Monto       float64
	Descripcion string
	Err         error
}

func main() {
	// 1. Crear el scanner para stdin
	var lineas []string
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Introduce líneas (Ctrl+D para terminar):")

	// 2. Carga de datos
	for scanner.Scan() {
		linea := scanner.Text() // 3. Obtener el texto
		lineas = append(lineas, linea)
	}

	lineasProcesadas := cargarProcesarDatos(lineas)

	if len(lineasProcesadas) < 1 {
		fmt.Printf("Deben existir gastos para realizar una lista y un reporte.")
	} else {
		reporte(lineasProcesadas)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error leyendo stdin:", err)
	}
}

func cargarProcesarDatos(lineas []string) []Reporte {
	var lista []Reporte

	for _, l := range lineas {
		monto, descripcion, err := parseExpense(l)

		if err != nil {
			expense := Reporte{
				Monto:       monto,
				Descripcion: "Error en la linea " + l,
				Err:         err,
			}
			lista = append(lista, expense)
			continue
		}

		expense := Reporte{Monto: monto, Descripcion: descripcion, Err: nil}

		lista = append(lista, expense)
	}

	return lista
}

func reporte(lista []Reporte) {
	var maximoValor, minimoValor Reporte
	var suma float64
	var errores int
	var inicializado bool
	procesados := len(lista)

	for _, r := range lista {
		// Capturando el error
		if r.Err != nil {
			errores++
			fmt.Printf("[ERR] %v \n", r.Err)
			continue
		}
		// Logica para lineas validas
		fmt.Printf("[OK] %s \t\t %.2f \n", r.Descripcion, r.Monto)

		if r.Monto >= maximoValor.Monto {
			maximoValor = r
		}

		if !inicializado {
			inicializado = true
			minimoValor = r
		} else if r.Monto <= minimoValor.Monto {
			minimoValor = r
		}

		suma += r.Monto
	}

	fmt.Printf("\n\n --- TOTALES --- \n")
	fmt.Printf("Procesados:  %d  | Validos:  %d  |  Errores: %d \n", procesados, procesados-errores, errores)
	fmt.Printf("Suma:\t %.2f \nMaximo:\t %.2f \t(%s)\nMinimo:\t %.2f \t(%s)", suma, maximoValor.Monto, maximoValor.Descripcion, minimoValor.Monto, minimoValor.Descripcion)
}

// =================================================================
//							PARSERS
// =================================================================

func parseExpense(input string) (float64, string, error) {
	parts := strings.Fields(input)

	leng := len(parts)
	if leng < 2 {
		return 0, "", fmt.Errorf("error pre-parseo, la logitud del string es menor a 2. se necesita monto y descripcion")
	}

	var descripcion string

	monto, posicion, err := getFloatAndPosition(parts)

	if err != nil {
		return 0, "", fmt.Errorf("error intentando hacer la conversion del tipo float: %w", err)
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
		err = fmt.Errorf("error: no hay numeros validos en ambos extremos")
		return 0, 0, err
	}

	return monto, posicion, nil
}
