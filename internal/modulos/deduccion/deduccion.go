package deduccion

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"logica/internal/formula"
)

const Nombre = "deduccion"

// Evitar demostraciones gigantes
const maxPasos = 100

// Un renglón de la demostración
type Paso struct {
	Formula     string `json:"formula"`
	Regla       string `json:"regla"`
	Referencias []int  `json:"referencias"` // números de paso, empiezan en 1
}

// Lo que manda el frontend
type Entrada struct {
	Premisas   []string `json:"premisas"`
	Conclusion string   `json:"conclusion"`
	Pasos      []Paso   `json:"pasos"`
}

// El veredicto de cada paso
type Revision struct {
	Numero  int    `json:"numero"`
	Formula string `json:"formula"`
	Regla   string `json:"regla"`
	Ok      bool   `json:"ok"`
	Detalle string `json:"detalle"`
}

// Lo que regresa el módulo
type Salida struct {
	Valida bool       `json:"valida"`
	Motivo string     `json:"motivo"`
	Pasos  []Revision `json:"pasos"`
}

// Revisar cada paso de la demostración y que termine en la conclusión
func Resolver(entrada json.RawMessage) (any, error) {
	var e Entrada

	if err := json.Unmarshal(entrada, &e); err != nil {
		return nil, fmt.Errorf("la entrada no tiene el formato esperado: %w", err)
	}

	if len(e.Pasos) == 0 || len(e.Pasos) > maxPasos {
		return nil, fmt.Errorf("la demostración debe tener entre 1 y %d pasos", maxPasos)
	}

	// Leer las premisas y la conclusión
	premisas := make([]formula.Formula, 0, len(e.Premisas))
	for _, texto := range e.Premisas {
		f, err := formula.Parsear(texto)
		if err != nil {
			return nil, fmt.Errorf("premisa %q: %w", texto, err)
		}

		premisas = append(premisas, f)
	}

	conclusion, err := formula.Parsear(e.Conclusion)
	if err != nil {
		return nil, fmt.Errorf("conclusión %q: %w", e.Conclusion, err)
	}

	// Constantes que ya aparecieron (para IE)
	usadas := argumentos(conclusion)
	for _, f := range premisas {
		agregar(usadas, f)
	}

	// Fórmula de cada paso ya leído; nil si el paso falló
	formulas := make([]formula.Formula, len(e.Pasos))
	salida := Salida{Valida: true}

	for i, paso := range e.Pasos {
		// Aceptar "mp" igual que "MP"
		paso.Regla = strings.ToUpper(strings.TrimSpace(paso.Regla))

		f, detalle := revisar(paso, i+1, formulas, premisas, usadas)

		ok := detalle == ""
		if ok {
			formulas[i] = f
			detalle = "correcto"
		} else {
			salida.Valida = false
		}

		// Las constantes de este paso ya no son nuevas para los siguientes
		if f != nil {
			agregar(usadas, f)
		}

		salida.Pasos = append(salida.Pasos, Revision{
			Numero:  i + 1,
			Formula: paso.Formula,
			Regla:   paso.Regla,
			Ok:      ok,
			Detalle: detalle,
		})
	}

	// El último paso tiene que ser la conclusión
	ultima := formulas[len(formulas)-1]
	switch {
	case !salida.Valida:
		salida.Motivo = "hay pasos incorrectos"
	case !iguales(ultima, conclusion):
		salida.Valida = false
		salida.Motivo = "el último paso no es la conclusión " + formula.Escribir(conclusion)
	default:
		salida.Motivo = "cada paso está justificado y se llegó a la conclusión"
	}

	return salida, nil
}

// Regresar la fórmula del paso y un texto vacío si es correcto, o el motivo si no
func revisar(paso Paso, numero int, formulas, premisas []formula.Formula, usadas map[string]bool) (formula.Formula, string) {
	f, err := formula.Parsear(paso.Formula)
	if err != nil {
		return nil, err.Error()
	}

	if paso.Regla == "PREMISA" {
		if !slices.ContainsFunc(premisas, func(p formula.Formula) bool { return iguales(p, f) }) {
			return f, "no está entre las premisas"
		}

		return f, ""
	}

	r, ok := reglas[paso.Regla]
	if !ok {
		return f, fmt.Sprintf("la regla %q no existe", paso.Regla)
	}

	if len(paso.Referencias) != r.refs {
		return f, fmt.Sprintf("%s necesita %d referencia(s)", paso.Regla, r.refs)
	}

	// Juntar las fórmulas de los pasos citados
	var citadas []formula.Formula
	for _, ref := range paso.Referencias {
		if ref < 1 || ref >= numero {
			return f, fmt.Sprintf("el paso %d no existe antes de este", ref)
		}

		if formulas[ref-1] == nil {
			return f, fmt.Sprintf("se apoya en el paso %d, que no es correcto", ref)
		}

		citadas = append(citadas, formulas[ref-1])
	}

	if !r.revisar(citadas, f) {
		return f, fmt.Sprintf("%s no aplica: %s", paso.Regla, r.patron)
	}

	// IE: la constante tiene que ser nueva
	if paso.Regla == "IE" {
		e := citadas[0].(formula.Existe)
		c, _ := constante(e.Variable, e.Cuerpo, f)

		if usadas[c] {
			return f, fmt.Sprintf("IE exige una constante nueva y %q ya apareció antes", c)
		}
	}

	return f, ""
}
