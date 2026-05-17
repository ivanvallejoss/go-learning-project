package expense

import "fmt"

// FORMATTER
type Formatter interface {
	Format(e Expense) string
}

// TEXT
type TextFormatter struct{}

func (t TextFormatter) Format(e Expense) string {
	return e.String()
}

// CSV
type CSVFormatter struct{}

func (csv CSVFormatter) Format(e Expense) string {
	return fmt.Sprintf("%s, %.2f", e.Descripcion, e.Monto)
}
