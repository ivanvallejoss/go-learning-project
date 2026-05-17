package main

import (
	"bufio"
	"fmt"
	"os"
	"sync"

	"github.com/ivanvallejoss/block4/expense"
)

type Result struct {
	Exp expense.Expense
	Err error
}

func main() {
	// 0 -- Getting Ready

	// Channels without buffer to get a sync comunication
	lineaCh := make(chan string)
	resultCh := make(chan Result)

	// WaitGroup observing the workers (Parsers)
	var wg sync.WaitGroup

	// 1 -- Producer (reads stdin)
	go func() {
		scanner := bufio.NewScanner(os.Stdin)

		// Keeps reading until it receives an EOF
		for scanner.Scan() {
			lineaCh <- scanner.Text()
		}

		// EOF reached: closing the channel
		close(lineaCh)
	}()

	// 2 -- Parser (Worker pool)
	const numWorkers = 1

	for i := 0; i < numWorkers; i++ {
		wg.Add(1) // A new worker is joining

		go func(workerID int) {
			defer wg.Done()

			// When lineaCh gets close this for ends
			for linea := range lineaCh {
				exp, err := expense.ParseExpense(linea)
				resultCh <- Result{Exp: exp, Err: err}
			}
		}(i)
	}

	// The observer (closing coordinator)

	// This goroutin is in charge of closing the channel when every worker is done
	// If wg.Wait where straight in main we'd have been blocking the code
	go func() {
		wg.Wait()
		close(resultCh)
	}()

	// 3 -- Consumer (Final Report)

	// This is NOT a new separate goroutine
	// This is running in main
	// This is what keeps the code alive

	fmt.Println("---- INICIANDO PROCESAMIENTO ----")
	fmt.Println("Por favor, ingrese su gasto:")
	var validos []expense.Expense
	var errores []error

	for res := range resultCh {
		if res.Err != nil {
			errores = append(errores, res.Err)
			continue
		}
		validos = append(validos, res.Exp)
	}

	reporte(validos, errores)

	fmt.Println("---- REPORTE FINALIZADO, PROGRAMA TERMINADO ----")
}

func reporte(validos []expense.Expense, errores []error) {
	var montoFinal float64
	operacionesValidas := len(validos)
	operacionesErroneas := len(errores)
	operacionesTotales := operacionesErroneas + operacionesValidas

	fmt.Printf("\n\nOperaciones validas: %d\n", operacionesValidas)
	fmt.Printf("Operaciones erroneas: %d\n", operacionesErroneas)
	fmt.Printf("Operaciones totales: %d\n", operacionesTotales)
	fmt.Println("---------------------------------------------")
	for _, exp := range validos {
		fmt.Printf("[PROCESADO] %s\n", exp)
		montoFinal += exp.Monto
	}
	for _, err := range errores {
		fmt.Printf("[ERROR] %v\n", err)
	}
	fmt.Printf("Monto total: $%.2f\n", montoFinal)
}
