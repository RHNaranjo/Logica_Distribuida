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
func entrada(formula string) json.RawMessage {
	return json.RawMessage(fmt.Sprintf(`{%s, "formula": %q}`, modelo, formula))
}

// Resolver y regresar la salida, o detener la prueba si hubo error
func resolver(t *testing.T, e json.RawMessage) Salida {
	t.Helper()

	salida, err := Resolver(e)
	if err != nil {
		t.Fatalf("%s: error inesperado: %v", e, err)
	}

	return salida.(Salida)
}

// Valor de la fórmula completa (la última columna) en cada mundo
func ultima(s Salida) []bool {
	return s.Columnas[len(s.Columnas)-1].Valores
}

func TestResolver(t *testing.T) {
	// Un valor por mundo: [mundo 0, mundo 1, mundo 2]
	casos := []struct {
		formula string
		valores []bool
	}{
		{"p", []bool{true, false, true}},
		{"[]p", []bool{false, true, false}}, // 0 ve a 1 (falsa); 1 ve a 2; 2 ve a 1
		{"<>p", []bool{true, true, false}},  // 0 se ve a sí mismo
		{"[]q", []bool{true, false, true}},
		{"[][]p", []bool{false, false, true}}, // ciclo 1 -> 2 -> 1: termina
		{"<><>p", []bool{true, false, true}},
		{"[](p -> q)", []bool{true, false, true}},
		{"~[]p <-> <>~p", []bool{true, true, true}}, // dualidad
	}

	for _, c := range casos {
		s := resolver(t, entrada(c.formula))

		if got := ultima(s); !slices.Equal(got, c.valores) {
			t.Errorf("%s: se esperaba %v, hubo %v", c.formula, c.valores, got)
		}
	}
}

// Las columnas crecen como en una tabla de verdad, sin repetir
func TestColumnas(t *testing.T) {
	s := resolver(t, entrada("[](p -> <>q)"))

	var nombres []string
	for _, c := range s.Columnas {
		nombres = append(nombres, c.Formula)
	}

	esperadas := []string{"p", "q", "<>q", "p -> <>q", "[](p -> <>q)"}
	if !slices.Equal(nombres, esperadas) {
		t.Errorf("se esperaban %v, hubo %v", esperadas, nombres)
	}

	// <>q: 0 se ve a sí mismo, 1 sólo ve a 2 (sin q), 2 ve a 1
	if got := s.Columnas[2].Valores; !slices.Equal(got, []bool{true, false, true}) {
		t.Errorf("<>q: se esperaba [true false true], hubo %v", got)
	}

	// Una traza por mundo
	if len(s.Trazas) != 3 || len(s.Trazas[0]) == 0 {
		t.Errorf("se esperaba una traza no vacía por mundo, hubo %v", s.Trazas)
	}
}

// Sin sucesores: [] es verdadera por vacuidad y <> es falsa
func TestSinSucesores(t *testing.T) {
	sin := `{"num_mundos": "2", "relaciones": "", "valuaciones": "", "formula": %q}`

	casos := map[string]bool{"[]p": true, "[]~p": true, "<>p": false, "<>(p | ~p)": false}

	for f, esperado := range casos {
		s := resolver(t, json.RawMessage(fmt.Sprintf(sin, f)))

		if got := ultima(s); !slices.Equal(got, []bool{esperado, esperado}) {
			t.Errorf("%s sin sucesores: se esperaba %v en los dos mundos, hubo %v", f, esperado, got)
		}
	}
}

func TestResolverErrores(t *testing.T) {
	casos := []json.RawMessage{
		json.RawMessage(`no es json`),
		entrada(""),
		entrada("[]p &"),
		json.RawMessage(`{"num_mundos": "0", "formula": "p"}`),
		json.RawMessage(`{"num_mundos": "21", "formula": "p"}`),
		json.RawMessage(`{"num_mundos": "2", "relaciones": "<0,5>", "formula": "p"}`),
		json.RawMessage(`{"num_mundos": "2", "valuaciones": "{0 | p, ~p}", "formula": "p"}`),
		// 20 mundos todos conectados y 4 [] que nunca fallan: 20^4 pasos, se corta
		json.RawMessage(`{"num_mundos": "20", "relaciones": "` + completo(20) + `", "formula": "[][][][]~p"}`),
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
