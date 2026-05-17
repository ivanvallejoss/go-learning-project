package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"

	"github.com/ivanvallejoss/block2/expense"
)

func main() {
	// 1. Crear el scanner para stdin
	formato := flag.String("format", "text", "Formato de salida: texto o csv")
	flag.Parse()

	var formatter expense.Formatter

	switch *formato {
	case "csv":
		formatter = expense.CSVFormatter{}
	case "text":
		formatter = expense.TextFormatter{}
	default:
		fmt.Println("Formato no reconocido. Se utilizara el formato: texto.")
		formatter = expense.TextFormatter{}
	}

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Introduce líneas (Ctrl+D para terminar):")

	// 2. Carga de datos
	for scanner.Scan() {
		linea := scanner.Text() // 3. Obtener el texto
		gasto, err := expense.ParseExpense(linea)

		if err != nil {
			fmt.Printf("[ERR] %v\n", err)
			continue
		}

		fmt.Println(formatter.Format(gasto))
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error leyendo stdin:", err)
	}
}
