import { useState } from "react";

import { pedir, type Respuesta } from "./api";

// El middleware responde {"resultado": {...}} o, si el módulo rechaza la entrada, {"error": "..."}
type Cuerpo<T> = { resultado?: T; error?: string };

// Estado de las peticiones a /api/{modulo}/resolver; lo comparten los tres paneles
export function useResolver<T>(modulo: string) {
  const [respuesta, setRespuesta] = useState<Respuesta<Cuerpo<T>> | null>(null);
  const [fallo, setFallo] = useState<string | null>(null);
  const [enviado, setEnviado] = useState(false);

  // Mandar la entrada y regresar el resultado si salió bien
  async function resolver(entrada: unknown): Promise<T | null> {
    setEnviado(true);
    setFallo(null);

    try {
      const r = await pedir<Cuerpo<T>>(`/api/${modulo}/resolver`, entrada);
      setRespuesta(r);
      return r.ok ? (r.datos.resultado ?? null) : null;
    } catch {
      // Ni siquiera llegó al middleware
      setRespuesta(null);
      setFallo("No hay contacto con el middleware");
      return null;
    } finally {
      setEnviado(false);
    }
  }

  // Resultado de la última petición, sólo si salió bien
  const resultado = respuesta?.ok ? (respuesta.datos.resultado ?? null) : null;

  return { respuesta, fallo, enviado, resultado, resolver };
}
