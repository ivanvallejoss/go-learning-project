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
	// 0 -- PREPARACION

	// Canales sin buffer para comunicacion sincrona
	lineaCh := make(chan string)
	resultCh := make(chan Result)

	// El WaitGroup para vigilar a los workers (Parsers)
	var wg sync.WaitGroup

	// 1 -- Producer (lee el stdin)
	go func() {
		scanner := bufio.NewScanner(os.Stdin)

		// Se bloquea leyendo hasta recibir un EOF
		for scanner.Scan() {
			lineaCh <- scanner.Text()
		}

		// EOF alcanzado: cerramos la cinta transportadora
		close(lineaCh)
	}()

	// 2 -- Parser (Worker pool)
	const numWorkers = 1

	for i := 0; i < numWorkers; i++ {
		wg.Add(1) // Avisamos que un nuevo operario entra a trabajar

		go func(workerID int) {
			defer wg.Done() // Al terminar su funcion, avisa que se va

			// El range compite amigablemente por las lineas
			// Cuando lineaCh se cierre, este for termina automaticamente
			for linea := range lineaCh {
				exp, err := expense.ParseExpense(linea)
				resultCh <- Result{Exp: exp, Err: err}
			}
		}(i)
	}

	// El vigilante (Coordinador de cierre)

	// Esta goroutine solo existe para esperar y cerrar la puerta
	// Si pusieramos wg.Wait() directamente en main, bloqueariamos el programa
	go func() {
		wg.Wait()
		close(resultCh)
	}()

	// 3 -- Consumer (Reporte Final)

	// Esto NO corre en una goroutine separada
	// Corre en el hilo principal (main)
	// Esto es lo que mantiene vivo al programa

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
