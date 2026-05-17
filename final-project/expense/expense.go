package expense

import (
	"fmt"
)

// EXPENSES
type Expense struct {
	Monto       float64 `json:"monto"`
	Descripcion string  `json:"descripcion"`
}

func (e Expense) String() string {
	return fmt.Sprintf("Descripcion: [%s] | Monto: $%.2f", e.Descripcion, e.Monto)
}

func (e Expense) IsValid() bool {
	return e.Descripcion != "" && e.Monto > 0
}

// EXPENSE'S CONSTRUCTOR
func NewExpense(monto float64, descripcion string) (Expense, error) {
	if monto <= 0 {
		return Expense{}, &ParseError{
			Kind:  ErrKindNoAmount,
			Input: "",
			Cause: nil,
		}
	}
	if descripcion == "" {
		return Expense{}, &ParseError{
			Kind:  ErrKindNoDescription,
			Input: descripcion,
			Cause: nil,
		}
	}

	return Expense{Monto: monto, Descripcion: descripcion}, nil
}
