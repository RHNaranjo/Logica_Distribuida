package deduccion

import (
	"encoding/json"
	"strings"
	"testing"
)

// Revisar una demostración escrita como en el frontend: "formula | REGLA | 1,3"
func demostrar(t *testing.T, premisas []string, conclusion string, renglones ...string) Salida {
	t.Helper()

	e := Entrada{Premisas: premisas, Conclusion: conclusion}
	for _, r := range renglones {
		// Leer de derecha a izquierda: la fórmula también puede tener |
		partes := strings.Split(r, "|")
		paso := Paso{}

		ultima := strings.TrimSpace(partes[len(partes)-1])
		if len(partes) > 2 && ultima[0] >= '0' && ultima[0] <= '9' {
			json.Unmarshal([]byte("["+ultima+"]"), &paso.Referencias)
			partes = partes[:len(partes)-1]
		}

		paso.Regla = strings.TrimSpace(partes[len(partes)-1])
		paso.Formula = strings.Join(partes[:len(partes)-1], "|")
		e.Pasos = append(e.Pasos, paso)
	}

	crudo, _ := json.Marshal(e)
	salida, err := Resolver(crudo)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}

	return salida.(Salida)
}

// Una demostración correcta por cada regla
func TestValidas(t *testing.T) {
	casos := []struct {
		nombre     string
		premisas   []string
		conclusion string
		pasos      []string
	}{
		{
			"ejemplo",
			[]string{"p -> q", "q -> r", "p"},
			"r",
			[]string{"p -> q | PREMISA", "q -> r | PREMISA", "p | PREMISA", "q | MP | 1,3", "r | MP | 2,4"},
		},
		{
			"MP al revés",
			[]string{"p -> q", "p"},
			"q",
			[]string{"p -> q | PREMISA", "p | PREMISA", "q | mp | 2,1"},
		},
		{
			"MT",
			[]string{"p -> q", "~q"},
			"~p",
			[]string{"p -> q | PREMISA", "~q | PREMISA", "~p | MT | 1,2"},
		},
		{
			"SH",
			[]string{"p -> q", "q -> r"},
			"p -> r",
			[]string{"p -> q | PREMISA", "q -> r | PREMISA", "p -> r | SH | 1,2"},
		},
		{
			"SD",
			[]string{"p | q", "~p"},
			"q",
			[]string{"p | q | PREMISA", "~p | PREMISA", "q | SD | 1,2"},
		},
		{
			"SIMP y CONJ",
			[]string{"p & q"},
			"q & p",
			[]string{"p & q | PREMISA", "p | SIMP | 1", "q | SIMP | 1", "q & p | CONJ | 3,2"},
		},
		{
			"AD",
			[]string{"p"},
			"p | r",
			[]string{"p | PREMISA", "p | r | AD | 1"},
		},
		{
			"DN",
			[]string{"~~p"},
			"~~p",
			[]string{"~~p | PREMISA", "p | DN | 1", "~~p | DN | 2"},
		},
		{
			"Sócrates",
			[]string{"∀x (Hx -> Mx)", "Hsocrates"},
			"Msocrates",
			[]string{"∀x (Hx -> Mx) | PREMISA", "Hsocrates | PREMISA", "Hsocrates -> Msocrates | IU | 1", "Msocrates | MP | 3,2"},
		},
		{
			"IE antes que IU",
			[]string{"∃x Hx", "∀x (Hx -> p)"},
			"p",
			[]string{"∃x Hx | PREMISA", "∀x (Hx -> p) | PREMISA", "Ha | IE | 1", "Ha -> p | IU | 2", "p | MP | 4,3"},
		},
	}

	for _, c := range casos {
		s := demostrar(t, c.premisas, c.conclusion, c.pasos...)
		if !s.Valida {
			t.Errorf("%s: debió ser válida: %s %+v", c.nombre, s.Motivo, s.Pasos)
		}
	}
}

// Cambiar MP por MT marca el paso y los que dependen de él
func TestMTenVezDeMP(t *testing.T) {
	s := demostrar(t, []string{"p -> q", "q -> r", "p"}, "r",
		"p -> q | PREMISA", "q -> r | PREMISA", "p | PREMISA", "q | MT | 1,3", "r | MP | 2,4")

	if s.Valida || s.Pasos[3].Ok || s.Pasos[4].Ok {
		t.Fatalf("los pasos 4 y 5 debieron fallar: %+v", s.Pasos)
	}

	if !strings.Contains(s.Pasos[3].Detalle, "MT no aplica") || !strings.Contains(s.Pasos[4].Detalle, "paso 4") {
		t.Errorf("explicaciones inesperadas: %q / %q", s.Pasos[3].Detalle, s.Pasos[4].Detalle)
	}
}

// Cada demostración tiene un error en su último paso
func TestInvalidas(t *testing.T) {
	casos := []struct {
		nombre, detalle string
		premisas        []string
		conclusion      string
		pasos           []string
	}{
		{
			"premisa inventada", "no está entre las premisas",
			[]string{"p"},
			"q",
			[]string{"q | PREMISA"},
		},
		{
			"regla inexistente", "no existe",
			[]string{"p"},
			"p",
			[]string{"p | PREMISA", "p | XYZ | 1"},
		},
		{
			"faltan referencias", "necesita 2",
			[]string{"p -> q", "p"},
			"q",
			[]string{"p -> q | PREMISA", "p | PREMISA", "q | MP | 1"},
		},
		{
			"referencia al futuro", "no existe antes",
			[]string{"p"},
			"p | q",
			[]string{"p | PREMISA", "p | q | AD | 2"},
		},
		{
			"fórmula mal escrita", "ERROR",
			[]string{"p"},
			"p",
			[]string{"p | PREMISA", "p & | SIMP | 1"},
		},
		{
			"falacia: afirmar el consecuente", "MP no aplica",
			[]string{"p -> q", "q"},
			"p",
			[]string{"p -> q | PREMISA", "q | PREMISA", "p | MP | 1,2"},
		},
		{
			"IU de un existencial", "IU no aplica",
			[]string{"∃x Hx"},
			"Ha",
			[]string{"∃x Hx | PREMISA", "Ha | IU | 1"},
		},
		{
			"IE con constante usada", "constante nueva",
			[]string{"∃x Hx", "∀x (Hx -> p)"},
			"p",
			[]string{"∃x Hx | PREMISA", "∀x (Hx -> p) | PREMISA", "Ha -> p | IU | 2", "Ha | IE | 1"},
		},
		{
			"IE con constante de una premisa", "constante nueva",
			[]string{"∃x Hx", "Ga"},
			"Ha",
			[]string{"∃x Hx | PREMISA", "Ha | IE | 1"},
		},
	}

	for _, c := range casos {
		s := demostrar(t, c.premisas, c.conclusion, c.pasos...)
		ultimo := s.Pasos[len(s.Pasos)-1]

		if s.Valida || ultimo.Ok || !strings.Contains(ultimo.Detalle, c.detalle) {
			t.Errorf("%s: se esperaba un error con %q, hubo ok=%v %q", c.nombre, c.detalle, ultimo.Ok, ultimo.Detalle)
		}
	}
}

// Todos los pasos están bien, pero no se llega a la conclusión
func TestSinConclusion(t *testing.T) {
	s := demostrar(t, []string{"p -> q", "p"}, "r", "p -> q | PREMISA", "p | PREMISA", "q | MP | 1,2")

	if s.Valida || !strings.Contains(s.Motivo, "no es la conclusión") {
		t.Errorf("debió fallar por la conclusión: %q", s.Motivo)
	}
}

// Entradas que ni siquiera se pueden revisar: 400
func TestErrores(t *testing.T) {
	casos := []string{
		`no es json`,
		`{"premisas": ["p"], "conclusion": "p", "pasos": []}`,
		`{"premisas": ["p &"], "conclusion": "p", "pasos": [{"formula": "p", "regla": "PREMISA"}]}`,
		`{"premisas": ["p"], "conclusion": "", "pasos": [{"formula": "p", "regla": "PREMISA"}]}`,
	}

	for _, c := range casos {
		if _, err := Resolver(json.RawMessage(c)); err == nil {
			t.Errorf("%s debió fallar y no falló", c)
		}
	}
}
