package mundos

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
)

// El modelo del ejemplo: ciclo entre 1 y 2, bucle en 0
const modelo = `"num_mundos": "3",
	"relaciones": "<0,0>, <0,1>, <1,2>, <2,1>",
	"valuaciones": "{0 | p, q}, {1 | ~p, q}, {2 | p}"`

// Armar la entrada con el modelo del ejemplo
func entrada(formula string, mundo int) json.RawMessage {
	return json.RawMessage(fmt.Sprintf(`{%s, "formula": %q, "mundo": %d}`, modelo, formula, mundo))
}

func TestResolver(t *testing.T) {
	casos := []struct {
		formula   string
		mundo     int
		resultado bool
	}{
		{"p", 0, true},
		{"p", 1, false},
		{"[]p", 0, false}, // falla en el mundo 1
		{"<>p", 0, true},  // el mundo 0 se ve a sí mismo
		{"[]q", 0, true},
		{"[]p", 1, true}, // su único sucesor es 2
		{"[][]p", 0, false},
		{"[][]p", 1, false}, // ciclo 1 -> 2 -> 1: termina
		{"<><>p", 2, true},
		{"[](p -> q)", 1, false},
		{"~[]p <-> <>~p", 0, true}, // dualidad
	}

	for _, c := range casos {
		salida, err := Resolver(entrada(c.formula, c.mundo))
		if err != nil {
			t.Fatalf("%s en %d: error inesperado: %v", c.formula, c.mundo, err)
		}

		s := salida.(Salida)
		if s.Resultado != c.resultado {
			t.Errorf("%s en %d: se esperaba %v, hubo %v\n%v", c.formula, c.mundo, c.resultado, s.Resultado, s.Traza)
		}
	}
}

// Sin sucesores: [] es verdadera por vacuidad y <> es falsa
func TestSinSucesores(t *testing.T) {
	sin := `{"num_mundos": "2", "relaciones": "", "valuaciones": "", "formula": "%s", "mundo": 0}`

	casos := map[string]bool{"[]p": true, "[]~p": true, "<>p": false, "<>(p | ~p)": false}

	for f, esperado := range casos {
		salida, err := Resolver(json.RawMessage(fmt.Sprintf(sin, f)))
		if err != nil {
			t.Fatalf("%s: error inesperado: %v", f, err)
		}

		if salida.(Salida).Resultado != esperado {
			t.Errorf("%s sin sucesores: se esperaba %v", f, esperado)
		}
	}
}

func TestVerdaderaEn(t *testing.T) {
	salida, err := Resolver(entrada("[]p", 0))
	if err != nil {
		t.Fatal(err)
	}

	// 0 ve a 1 (falsa); 1 ve a 2 (verdadera); 2 ve a 1 (falsa)
	if got := salida.(Salida).VerdaderaEn; !slices.Equal(got, []int{1}) {
		t.Errorf("se esperaba [1], hubo %v", got)
	}
}

func TestResolverErrores(t *testing.T) {
	casos := []json.RawMessage{
		json.RawMessage(`no es json`),
		entrada("", 0),
		entrada("[]p &", 0),
		entrada("p", 3),  // mundo fuera de rango
		entrada("p", -1), // mundo negativo
		json.RawMessage(`{"num_mundos": "0", "formula": "p", "mundo": 0}`),
		json.RawMessage(`{"num_mundos": "21", "formula": "p", "mundo": 0}`),
		json.RawMessage(`{"num_mundos": "2", "relaciones": "<0,5>", "formula": "p", "mundo": 0}`),
		json.RawMessage(`{"num_mundos": "2", "valuaciones": "{0 | p, ~p}", "formula": "p", "mundo": 0}`),
		// 20 mundos todos conectados y 4 [] que nunca fallan: 20^4 pasos, se corta
		json.RawMessage(`{"num_mundos": "20", "relaciones": "` + completo(20) + `", "formula": "[][][][]~p", "mundo": 0}`),
	}

	for _, c := range casos {
		if _, err := Resolver(c); err == nil {
			t.Errorf("%s debió fallar y no falló", c)
		}
	}
}

// Todas las relaciones posibles entre n mundos
func completo(n int) string {
	texto := ""
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			texto += fmt.Sprintf("<%d,%d>, ", i, j)
		}
	}

	return texto
}
