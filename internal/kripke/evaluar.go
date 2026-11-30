package kripke

import (
	"errors"
	"fmt"
	"strings"

	"logica/internal/formula"
)

// Cortar la evaluación si la traza crece de más (ej. [][][][][]p con muchos mundos)
const maxTraza = 500

var ErrDemasiadoGrande = errors.New("la evaluación es demasiado grande; usa menos mundos o menos operadores modales")

// Guardar el modelo y lo que se va anotando
type evaluador struct {
	modelo Modelo
	traza  []string
}

// Evaluar la fórmula en un mundo y regresar el resultado con su traza
func Evaluar(m Modelo, f formula.Formula, mundo int) (bool, []string, error) {
	if mundo < 0 || mundo >= m.NumMundos {
		return false, nil, fmt.Errorf("el mundo %d no existe; los mundos válidos son 0...%d", mundo, m.NumMundos-1)
	}

	e := &evaluador{modelo: m}
	resultado, err := e.en(f, mundo, 0)

	return resultado, e.traza, err
}

// Evaluar la fórmula en su mundo particular
// Con formula.Evaluar, con resultado de subformula (átomo )
func (e *evaluador) en(f formula.Formula, mundo, nivel int) (bool, error) {
	return formula.Evaluar(f, func(sub formula.Formula) (bool, error) {
		return e.atomo(sub, mundo, nivel)
	})
}

// Resolver variables, [] y <> en un mundo
func (e *evaluador) atomo(f formula.Formula, mundo, nivel int) (bool, error) {
	if len(e.traza) >= maxTraza {
		return false, ErrDemasiadoGrande
	}

	switch n := f.(type) {
	case formula.Variable:
		// Mundo cerrado: si no está entre las verdaderas, es falsa
		v := e.modelo.ValuacionDe(mundo).EsVerdadera(n.Nombre)
		e.anotar(nivel, "En el mundo %d, %s es %s", mundo, n.Nombre, texto(v))
		return v, nil

	case formula.Necesario:
		sucesores := e.modelo.Sucesores(mundo)
		e.anotar(nivel, "En el mundo %d se evalúa %s; sucesores: %v", mundo, formula.Escribir(f), sucesores)

		// Sin sucesores no hay contraejemplo
		if len(sucesores) == 0 {
			e.anotar(nivel, "El mundo %d no tiene sucesores: %s es verdadera", mundo, formula.Escribir(f))
			return true, nil
		}

		// Basta un sucesor donde falle
		for _, s := range sucesores {
			v, err := e.en(n.Modificada, s, nivel+1)
			if err != nil {
				return false, err
			}

			if !v {
				e.anotar(nivel, "Falla en el mundo %d: %s es falsa en el mundo %d", s, formula.Escribir(f), mundo)
				return false, nil
			}
		}

		e.anotar(nivel, "Se cumple en todos los sucesores: %s es verdadera en el mundo %d", formula.Escribir(f), mundo)
		return true, nil

	case formula.Posible:
		sucesores := e.modelo.Sucesores(mundo)
		e.anotar(nivel, "En el mundo %d se evalúa %s; sucesores: %v", mundo, formula.Escribir(f), sucesores)

		// Basta un sucesor donde se cumpla
		for _, s := range sucesores {
			v, err := e.en(n.Modificada, s, nivel+1)
			if err != nil {
				return false, err
			}

			if v {
				e.anotar(nivel, "Se cumple en el mundo %d: %s es verdadera en el mundo %d", s, formula.Escribir(f), mundo)
				return true, nil
			}
		}

		// Sin sucesores tampoco hay testigo
		e.anotar(nivel, "Ningún sucesor la cumple: %s es falsa en el mundo %d", formula.Escribir(f), mundo)
		return false, nil
	}

	return false, fmt.Errorf("no se pudo interpretar %q", formula.Escribir(f))
}

// Agregar un renglón a la traza, con sangría según la profundidad
func (e *evaluador) anotar(nivel int, formato string, args ...any) {
	e.traza = append(e.traza, strings.Repeat("  ", nivel)+fmt.Sprintf(formato, args...))
}

func texto(v bool) string {
	if v {
		return "verdadera"
	}

	return "falsa"
}
