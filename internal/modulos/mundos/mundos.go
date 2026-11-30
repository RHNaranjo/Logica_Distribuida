package mundos

import (
	"encoding/json"
	"fmt"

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
	Mundo       int    `json:"mundo"`
}

// Lo que regresa el módulo
type Salida struct {
	Formula     string   `json:"formula"`
	Mundo       int      `json:"mundo"`
	Resultado   bool     `json:"resultado"`
	VerdaderaEn []int    `json:"verdadera_en"` // mundos donde se cumple
	Traza       []string `json:"traza"`
}

// Armar el modelo, leer la fórmula y evaluarla desde el mundo pedido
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

	resultado, traza, err := kripke.Evaluar(modelo, f, e.Mundo)
	if err != nil {
		return nil, err
	}

	// Revisar los demás mundos, sin su traza
	verdaderaEn := []int{}
	for w := 0; w < modelo.NumMundos; w++ {
		v, _, err := kripke.Evaluar(modelo, f, w)
		if err != nil {
			return nil, err
		}

		if v {
			verdaderaEn = append(verdaderaEn, w)
		}
	}

	return Salida{
		Formula:     formula.Escribir(f),
		Mundo:       e.Mundo,
		Resultado:   resultado,
		VerdaderaEn: verdaderaEn,
		Traza:       traza,
	}, nil
}
