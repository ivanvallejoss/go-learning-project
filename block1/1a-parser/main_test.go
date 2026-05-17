package main

import (
	"errors"
	"testing"
)

func TestParseExpense(t *testing.T) {
	cases := []struct {
		name         string
		input        string
		expectedM    float64
		expectedDesc string
		expectErr    error
	}{
		{
			name:         "monto al inicio",
			input:        "150.50 Almuerzo trabajo",
			expectedM:    150.50,
			expectedDesc: "Almuerzo trabajo",
			expectErr:    nil,
		},
		{
			name:         "monto al final",
			input:        "Cena 2500.00",
			expectedM:    2500.00,
			expectedDesc: "Cena",
			expectErr:    nil,
		},
		{
			name:         "con decimales",
			input:        "99.99 Netflix",
			expectedM:    99.99,
			expectedDesc: "Netflix",
			expectErr:    nil,
		},
		{
			name:         "sin numero",
			input:        "compra sin precio",
			expectedM:    0,
			expectedDesc: "",
			expectErr:    ErrNoAmount,
		},
		{
			name:         "string vacio",
			input:        "",
			expectedM:    0,
			expectedDesc: "",
			expectErr:    ErrEmptyLine,
		},
		{
			name:         "un solo token (solo monto)",
			input:        "100",
			expectedM:    100.00,
			expectedDesc: "",
			expectErr:    ErrInsuficientParameters,
		},
	}

	for _, tc := range cases {
		// t.Run for subtests
		t.Run(tc.name, func(t *testing.T) {
			monto, desc, err := parseExpense(tc.input)

			// if the error is critical. we send "Fatalf"
			if tc.expectErr != nil {
				if !errors.Is(err, tc.expectErr) {
					t.Fatalf("Error incorrecto: se esperaba: %v, se obtuvo: %v", tc.expectErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("No se esperaba error pero ocurrio: %v", err)
			}
			if monto != tc.expectedM {
				t.Errorf("Monto incorrecto: esperado %.2f, obtenido %.2f", tc.expectedM, monto)
			}
			if desc != tc.expectedDesc {
				t.Errorf("Descripcion incorrecta: esperada %q, obtenido: %q", tc.expectedDesc, desc)
			}

		})
	}

}

func BenchmarkParseExpense(b *testing.B) {
	linea := "150.50 Almuerzo con clientes de la empresa"
	for i := 0; i < b.N; i++ {
		_, _, _ = parseExpense(linea)
	}
}
