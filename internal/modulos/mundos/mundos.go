package mundos

import (
	"encoding/json"
	"fmt"
	"sync"

	"logica/internal/formula"
	"logica/internal/kripke"
)

const Nombre = "mundos"

// Evitar modelos gigantes
const maxMundos = 20

// Lo que manda el frontend
type Entrada struct {
	NumMundos   string `json:"num_mundos"`
	Relaciones  string `json:"relaciones"`
	Valuaciones string `json:"valuaciones"`
	Formula     string `json:"formula"`
}

// Una columna de la tabla: una subfórmula y su valor en cada mundo
type Columna struct {
	Formula string `json:"formula"`
	Valores []bool `json:"valores"` // posición = número de mundo
}

// Lo que regresa el módulo
type Salida struct {
	Formula  string     `json:"formula"`
	Columnas []Columna  `json:"columnas"` // la última es la fórmula completa
	Trazas   [][]string `json:"trazas"`   // la traza de la fórmula completa en cada mundo
}

// Armar el modelo, leer la fórmula y evaluarla en todos los mundos
func Resolver(entrada json.RawMessage) (any, error) {
	var e Entrada

	if err := json.Unmarshal(entrada, &e); err != nil {
		return nil, fmt.Errorf("la entrada no tiene el formato esperado: %w", err)
	}

	modelo, err := kripke.ConstruirModelo(e.NumMundos, e.Relaciones, e.Valuaciones)
	if err != nil {
		return nil, err
	}

	if modelo.NumMundos > maxMundos {
		return nil, fmt.Errorf("el máximo es de %d mundos y se pidieron %d", maxMundos, modelo.NumMundos)
	}

	f, err := formula.Parsear(e.Formula)
	if err != nil {
		return nil, err
	}

	// Columnas: primero las variables, luego las subfórmulas de adentro hacia afuera
	var subs []formula.Formula
	for _, nombre := range formula.Variables(f) {
		subs = append(subs, formula.Variable{Nombre: nombre})
	}
	subs = append(subs, formula.Subformulas(f)...)

	// Dejar listo el lugar de cada mundo antes de arrancar
	salida := Salida{
		Formula: formula.Escribir(f),
		Trazas:  make([][]string, modelo.NumMundos),
	}
	for _, sub := range subs {
		salida.Columnas = append(salida.Columnas, Columna{
			Formula: formula.SinParentesis(formula.Escribir(sub)),
			Valores: make([]bool, modelo.NumMundos),
		})
	}

	// Evaluar todos los mundos a la vez: una goroutine por mundo
	errs := make([]error, modelo.NumMundos)
	var wg sync.WaitGroup

	for w := range modelo.NumMundos {
		wg.Go(func() {
			errs[w] = evaluarMundo(modelo, subs, w, &salida)
		})
	}

	wg.Wait()

	// Basta con reportar el primer error
	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}

	return salida, nil
}

// Llenar el renglón de un mundo; cada goroutine escribe sólo en la posición w
func evaluarMundo(m kripke.Modelo, subs []formula.Formula, w int, s *Salida) error {
	for j, sub := range subs {
		v, traza, err := kripke.Evaluar(m, sub, w)
		if err != nil {
			return err
		}

		s.Columnas[j].Valores[w] = v
		s.Trazas[w] = traza // se queda la de la última columna: la fórmula completa
	}

	return nil
}
