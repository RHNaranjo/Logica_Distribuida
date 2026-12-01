package deduccion

import "logica/internal/formula"

// Cuántas referencias pide, cómo se revisa y qué dice si no aplica
type regla struct {
	refs    int
	patron  string
	revisar func(citadas []formula.Formula, f formula.Formula) bool
}

var reglas = map[string]regla{
	// Modus ponens
	"MP": {2, "de A -> B y A se obtiene B", enCualquierOrden(mp)},
	// Modus tollens
	"MT": {2, "de A -> B y ~B se obtiene ~A", enCualquierOrden(mt)},
	// Silogismo hipotético
	"SH": {2, "de A -> B y B -> C se obtiene A -> C", enCualquierOrden(sh)},
	// Silogismo disyuntivo
	"SD": {2, "de A | B y ~A se obtiene B", enCualquierOrden(sd)},
	// Conjunción
	"CONJ": {2, "de A y B se obtiene A & B", enCualquierOrden(conj)},
	// Simplificación
	"SIMP": {1, "de A & B se obtiene A o B", simp},
	// Adición
	"AD": {1, "de A se obtiene A | B", ad},
	// Doble negacio´n
	"DN": {1, "de ~~A se obtiene A, y al revés", dn},
	// Instanciación universal
	"IU": {1, "de ∀x Px se obtiene Pc", iu},
	// Instanciación existencial
	"IE": {1, "de ∃x Px se obtiene Pc, con c nueva", ie},
}

// Negar una fórmula
func no(f formula.Formula) formula.Formula {
	return formula.No{Modificada: f}
}

// Comparar dos fórmulas por su texto con todos los paréntesis
func iguales(a, b formula.Formula) bool {
	return a != nil && b != nil && formula.Escribir(a) == formula.Escribir(b)
}

// Aceptar las dos referencias en el orden que sea:
// A -> B | A == B
// A | A -> B == B
func enCualquierOrden(r func(a, b, f formula.Formula) bool) func([]formula.Formula, formula.Formula) bool {
	return func(c []formula.Formula, f formula.Formula) bool {
		return r(c[0], c[1], f) || r(c[1], c[0], f)
	}
}

// Modus ponens
func mp(a, b, f formula.Formula) bool {
	c, ok := a.(formula.Condicional)
	return ok && iguales(c.Antecedente, b) && iguales(c.Consequente, f)
}

// Modus tollens
func mt(a, b, f formula.Formula) bool {
	c, ok := a.(formula.Condicional)
	return ok && iguales(no(c.Consequente), b) && iguales(no(c.Antecedente), f)
}

// Silogismo hipotético
func sh(a, b, f formula.Formula) bool {
	c1, ok1 := a.(formula.Condicional)
	c2, ok2 := b.(formula.Condicional)
	return ok1 && ok2 && iguales(c1.Consequente, c2.Antecedente) && iguales(formula.Condicional{Antecedente: c1.Antecedente, Consequente: c2.Consequente}, f)
}

// Silogismo disyuntivo
func sd(a, b, f formula.Formula) bool {
	o, ok := a.(formula.O)
	if !ok {
		return false
	}

	// Se niega un lado y queda el otro
	return (iguales(no(o.Antecedente), b) && iguales(o.Consequente, f)) ||
		(iguales(no(o.Consequente), b) && iguales(o.Antecedente, f))
}

// Conjunción
func conj(a, b, f formula.Formula) bool {
	return iguales(formula.Y{Antecedente: a, Consequente: b}, f)
}

// Simplificación
func simp(c []formula.Formula, f formula.Formula) bool {
	y, ok := c[0].(formula.Y)
	return ok && (iguales(y.Antecedente, f) || iguales(y.Consequente, f))
}

// Adición
func ad(c []formula.Formula, f formula.Formula) bool {
	o, ok := f.(formula.O)
	return ok && (iguales(o.Antecedente, c[0]) || iguales(o.Consequente, c[0]))
}

// Doble negación
func dn(c []formula.Formula, f formula.Formula) bool {
	return iguales(no(no(f)), c[0]) || iguales(no(no(c[0])), f)
}

// Instanciación universal
func iu(c []formula.Formula, f formula.Formula) bool {
	t, ok := c[0].(formula.ParaTodo)
	if !ok {
		return false
	}

	_, ok = constante(t.Variable, t.Cuerpo, f)
	return ok
}

// Instanciación existencial
func ie(c []formula.Formula, f formula.Formula) bool {
	e, ok := c[0].(formula.Existe)
	if !ok {
		return false
	}

	_, ok = constante(e.Variable, e.Cuerpo, f)
	return ok
}

// Obtener el predicado y el nombre de la variable
// "Spozole" -> ("S", "pozole"); "p" -> ("", "") porque es una proposición
func partir(nombre string) (string, string) {
	if len(nombre) > 1 && nombre[0] >= 'A' && nombre[0] <= 'Z' {
		return nombre[:1], nombre[1:]
	}

	return "", ""
}

// Cambiar el argumento x por c en todos los predicados
func sustituir(f formula.Formula, x, c string) formula.Formula {
	switch n := f.(type) {
	case formula.Variable:
		if predicado, arg := partir(n.Nombre); arg == x {
			return formula.Variable{Nombre: predicado + c}
		}
		return n
	case formula.No:
		return no(sustituir(n.Modificada, x, c))
	case formula.Y:
		return formula.Y{Antecedente: sustituir(n.Antecedente, x, c), Consequente: sustituir(n.Consequente, x, c)}
	case formula.O:
		return formula.O{Antecedente: sustituir(n.Antecedente, x, c), Consequente: sustituir(n.Consequente, x, c)}
	case formula.Condicional:
		return formula.Condicional{Antecedente: sustituir(n.Antecedente, x, c), Consequente: sustituir(n.Consequente, x, c)}
	case formula.Bicondicional:
		return formula.Bicondicional{Antecedente: sustituir(n.Antecedente, x, c), Consequente: sustituir(n.Consequente, x, c)}
	case formula.ParaTodo:
		// Otro ∀x adentro vuelve a atar la x y se deja igual
		if n.Variable == x {
			return n
		}
		return formula.ParaTodo{Variable: n.Variable, Cuerpo: sustituir(n.Cuerpo, x, c)}
	case formula.Existe:
		if n.Variable == x {
			return n
		}
		return formula.Existe{Variable: n.Variable, Cuerpo: sustituir(n.Cuerpo, x, c)}
	}

	return f
}

// Buscar la constante c tal que f = cuerpo con x cambiada por c
func constante(x string, cuerpo, f formula.Formula) (string, bool) {
	for c := range argumentos(f) {
		if iguales(sustituir(cuerpo, x, c), f) {
			return c, true
		}
	}

	return "", false
}

// Juntar los argumentos de los predicados: Hsocrates -> socrates
func argumentos(f formula.Formula) map[string]bool {
	vistos := make(map[string]bool)
	agregar(vistos, f)

	return vistos
}

func agregar(vistos map[string]bool, f formula.Formula) {
	for _, nombre := range formula.Variables(f) {
		if _, arg := partir(nombre); arg != "" {
			vistos[arg] = true
		}
	}
}
