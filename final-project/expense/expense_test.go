package expense

import (
	"errors"
	"testing"
)

func TestParseExpense(t *testing.T) {
	cases := []struct {
		name          string
		input         string
		expectedM     float64
		expectedDesc  string
		wantErr       bool
		expectedKind  ErrorKind
		expectedInput string
	}{
		{
			name:         "monto al inicio",
			input:        "150.50 Almuerzo trabajo",
			expectedM:    150.50,
			expectedDesc: "Almuerzo trabajo",
			wantErr:      false,
		},
		{
			name:         "monto al final",
			input:        "Cena 2500.00",
			expectedM:    2500.00,
			expectedDesc: "Cena",
			wantErr:      false,
		},
		{
			name:         "con decimales",
			input:        "99.99 Netflix",
			expectedM:    99.99,
			expectedDesc: "Netflix",
			wantErr:      false,
		},
		{
			name:          "sin numero",
			input:         "compra sin precio",
			expectedM:     0,
			expectedDesc:  "",
			wantErr:       true,
			expectedKind:  ErrKindNoAmount,
			expectedInput: "compra sin precio",
		},
		{
			name:          "string vacio",
			input:         "",
			expectedM:     0,
			expectedDesc:  "",
			wantErr:       true,
			expectedKind:  ErrKindEmptyLine,
			expectedInput: "",
		},
		{
			name:          "un solo token (solo monto)",
			input:         "100",
			expectedM:     100.00,
			expectedDesc:  "",
			wantErr:       true,
			expectedKind:  ErrKindInsufficientParams,
			expectedInput: "100",
		},
	}

	for _, tc := range cases {
		// Uso de t.Run para subtests
		t.Run(tc.name, func(t *testing.T) {
			var p *ParseError
			expense, err := ParseExpense(tc.input)

			// Validacion de error
			if tc.wantErr {
				if err == nil {
					t.Fatalf("se esperaba el error con Kind: %v, pero no se obtuvo nada", tc.expectedKind)
				}

				if !errors.As(err, &p) {
					t.Fatalf("se esperaba obtener: %T. se obtuve: %T", tc.expectedKind, err)
				}

				if p.Kind != tc.expectedKind {
					t.Fatalf("se esperaba el kind: %v, se obtuvo %v", tc.expectedKind, p.Kind)
				}

				if p.Input != tc.expectedInput {
					t.Errorf("se esperaba el input: %s, se obtuvo %s", tc.expectedInput, p.Input)
				}

				return
			}

			if err != nil {
				t.Fatalf("no se esperaba un error pero se recibio: %v", err)
			}

			if expense.Monto != tc.expectedM {
				t.Errorf("Monto incorrecto: esperado %.2f, obtenido %.2f", tc.expectedM, expense.Monto)
			}
			if expense.Descripcion != tc.expectedDesc {
				t.Errorf("Descripcion incorrecta: esperada %q, obtenido: %q", tc.expectedDesc, expense.Descripcion)
			}

		})
	}

}

func TestNewExpense(t *testing.T) {
	cases := []struct {
		name          string
		monto         float64
		descripcion   string
		expectedM     float64
		expectedDesc  string
		wantErr       bool
		expectedKind  ErrorKind
		expectedInput string
	}{
		{
			name:         "operacion exitosa",
			monto:        150.50,
			descripcion:  "Almuerzo en el trabajo",
			expectedM:    150.50,
			expectedDesc: "Almuerzo en el trabajo",
			wantErr:      false,
		},
		{
			name:          "monto negativo",
			monto:         -75.50,
			descripcion:   "laksndalk",
			expectedM:     0,
			expectedDesc:  "",
			wantErr:       true,
			expectedKind:  ErrKindNoAmount,
			expectedInput: "",
		},
		{
			name:          "monto cero",
			monto:         0,
			descripcion:   "aslbnfakljn",
			expectedM:     0,
			expectedDesc:  "",
			wantErr:       true,
			expectedKind:  ErrKindNoAmount,
			expectedInput: "",
		},
		{
			name:          "descripcion vacia",
			monto:         100.00,
			descripcion:   "",
			expectedM:     100.00,
			expectedDesc:  "",
			wantErr:       true,
			expectedKind:  ErrKindNoDescription,
			expectedInput: "",
		},
	}

	for _, tc := range cases {
		// Uso de t.Run para subtests
		t.Run(tc.name, func(t *testing.T) {
			var p *ParseError
			expense, err := NewExpense(tc.monto, tc.descripcion)

			// Validacion de error
			if tc.wantErr {
				if err == nil {
					t.Fatalf("se esperaba el error con Kind: %v, pero no se obtuvo nada", tc.expectedKind)
				}

				if !errors.As(err, &p) {
					t.Fatalf("se esperaba obtener: %T. se obtuve: %T", tc.expectedKind, err)
				}

				if p.Kind != tc.expectedKind {
					t.Fatalf("se esperaba el kind: %v, se obtuvo %v", tc.expectedKind, p.Kind)
				}

				if p.Input != tc.expectedInput {
					t.Errorf("se esperaba el input: %s, se obtuvo %s", tc.expectedInput, p.Input)
				}

				return
			}

			if err != nil {
				t.Fatalf("no se esperaba un error pero se recibio: %v", err)
			}

			if expense.Monto != tc.expectedM {
				t.Errorf("Monto incorrecto: esperado %.2f, obtenido %.2f", tc.expectedM, expense.Monto)
			}
			if expense.Descripcion != tc.expectedDesc {
				t.Errorf("Descripcion incorrecta: esperada %q, obtenido: %q", tc.expectedDesc, expense.Descripcion)
			}

		})
	}
}

func BenchmarkParseExpense(b *testing.B) {
	linea := "150.50 Almuerzo con clientes de la empresa"
	for i := 0; i < b.N; i++ {
		_, _ = ParseExpense(linea)
	}
}
