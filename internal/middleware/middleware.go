package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"
)

// Agregar el header a cada respuesta para saber quién fue el que respondió
func ConNodo(nodo string, siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// El header se escribe antes de delegar
		// Todo lo que viene después se ignora
		w.Header().Set("X-Nodo", nodo)
		siguiente.ServeHTTP(w, r)
	})
}

// Registrar peticiones y su tardanza
func ConLog(nodo string, siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()

		// Medir cuando el handler ya terminó
		siguiente.ServeHTTP(w, r)

		// El id se pone en automático con la función de 'ConPeticion'
		peticion := r.Header.Get("X-Peticion")

		// En caso de que el log no haya llegado por ahí
		if peticion == "" {
			peticion = "-"
		}

		// Con el contexto de la petición el log lleva el trace_id
		slog.InfoContext(r.Context(), "petición HTTP",
			"nodo", nodo,
			"peticion", peticion,
			"metodo", r.Method,
			"ruta", r.URL.Path,
			"duracion", time.Since(inicio).String(),
		)
	})
}

// Identificador único a cada petición que entra
func ConPeticion(siguiente http.Handler) http.Handler {
	var contador atomic.Uint64

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := fmt.Sprintf("p%d", contador.Add(1))

		// Viaja al LB y de ahí a la instancia
		r.Header.Set("X-Peticion", id)

		// En la respuesta, para buscarlo en los logs
		w.Header().Set("X-Peticion", id)

		siguiente.ServeHTTP(w, r)
	})
}
