import { useState } from "react";

import { teclados } from "../teclados";
import { useResolver } from "../useResolver";
import { Detalles } from "./Detalles";
import { ResultadoMundos, type Columna, type Evaluacion } from "./ResultadoMundos";
import { Teclado } from "./Teclado";

// Límites de la interfaz (el backend acepta hasta 20 mundos)
const maxMundos = 8;
const nombres = ["p", "q", "r", "s", "t"];

// Columnas que se van acumulando y el modelo para el que valen
type Acumulado = { clave: string; columnas: Columna[]; resaltada: string; trazas: string[][] };
const vacio: Acumulado = { clave: "", columnas: [], resaltada: "", trazas: [] };

// [1, 2, ..., n] para las listas de opciones
function hasta(n: number) {
  return Array.from({ length: n }, (_, i) => i + 1);
}

// Matriz llena de falso
function matriz(filas: number, columnas: number) {
  return Array.from({ length: filas }, () => Array<boolean>(columnas).fill(false));
}

// Copia de la matriz con una casilla volteada (el estado no se modifica en su lugar)
function voltear(m: boolean[][], i: number, j: number) {
  return m.map((fila, a) => fila.map((v, b) => (a === i && b === j ? !v : v)));
}

// Ejemplo: {0 | p, q}, {1 | ~p, q}, {2 | p, ~q}
function valuacionInicial() {
  const v = matriz(maxMundos, nombres.length);
  v[0][0] = v[0][1] = v[1][1] = v[2][0] = true;
  return v;
}

// Ejemplo: <0,0>, <0,1>, <1,2>, <2,1>
function relacionesIniciales() {
  const r = matriz(maxMundos, maxMundos);
  r[0][0] = r[0][1] = r[1][2] = r[2][1] = true;
  return r;
}

const etiqueta = "mb-1 block text-xs font-semibold text-slate-700";
const selector = "rounded border border-slate-300 px-1 py-0.5 font-mono text-sm";

export function PanelMundos() {
  const [numMundos, setNumMundos] = useState(3);
  const [numVariables, setNumVariables] = useState(2);
  const [valuacion, setValuacion] = useState(valuacionInicial);
  const [relaciones, setRelaciones] = useState(relacionesIniciales);
  const [formula, setFormula] = useState("<>p");
  const [acumulado, setAcumulado] = useState(vacio);
  const { respuesta, fallo, enviado, resolver } = useResolver<Evaluacion>("mundos");

  // Sólo cuenta la parte visible de las matrices
  const mundos = hasta(numMundos).map((n) => n - 1);
  const variables = nombres.slice(0, numVariables);

  // Texto que ya entiende el backend: {0 | p, ~q}, {1 | ~p, q}
  const valuaciones = mundos
    .map((w) => `{${w} | ${variables.map((v, k) => (valuacion[w][k] ? v : `~${v}`)).join(", ")}}`)
    .join(", ");

  // Un par <a,b> por cada casilla marcada
  const pares = mundos
    .flatMap((a) => mundos.filter((b) => relaciones[a][b]).map((b) => `<${a},${b}>`))
    .join(", ");

  // Si el modelo cambia, lo acumulado ya no vale
  const clave = `${valuaciones} ${pares}`;
  const actual = acumulado.clave === clave ? acumulado : vacio;

  // Las variables salen del cuestionario; lo demás se acumula con cada fórmula
  const columnas: Columna[] = [
    ...variables.map((v, k) => ({ formula: v, valores: mundos.map((w) => valuacion[w][k]) })),
    ...actual.columnas,
  ];

  async function evaluar() {
    if (enviado) return;

    const resultado = await resolver({ num_mundos: String(numMundos), relaciones: pares, valuaciones, formula });
    if (!resultado) return;

    // Agregar sólo las columnas que no estaban; si se repite la fórmula, la tabla no crece
    const nuevas = resultado.columnas.filter((c) => !columnas.some((vieja) => vieja.formula === c.formula));
    const ultima = resultado.columnas[resultado.columnas.length - 1].formula;

    setAcumulado({ clave, columnas: [...actual.columnas, ...nuevas], resaltada: ultima, trazas: resultado.trazas });
  }

  return (
    <section className="grid gap-6 lg:grid-cols-2">
      <div className="space-y-5">
        <div className="flex gap-6">
          <label>
            <span className={etiqueta}>1. ¿Cuántos mundos?</span>
            <select value={numMundos} onChange={(e) => setNumMundos(Number(e.target.value))} className={selector}>
              {hasta(maxMundos).map((n) => (
                <option key={n}>{n}</option>
              ))}
            </select>
          </label>

          <label>
            <span className={etiqueta}>2. ¿Cuántas variables por mundo?</span>
            <select value={numVariables} onChange={(e) => setNumVariables(Number(e.target.value))} className={selector}>
              {hasta(nombres.length).map((n) => (
                <option key={n}>{n}</option>
              ))}
            </select>
          </label>
        </div>

        <div>
          <span className={etiqueta}>3. Valor de cada variable (clic para cambiar)</span>
          <table className="border-collapse text-center font-mono text-sm">
            <thead>
              <tr>
                <th className="px-2 text-left text-xs text-slate-500">mundo</th>
                {variables.map((v) => (
                  <th key={v} className="px-2">{v}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {mundos.map((w) => (
                <tr key={w}>
                  <td className="px-2 text-left font-semibold">w{w}</td>
                  {variables.map((v, k) => (
                    <td key={v} className="p-0.5">
                      <button
                        type="button"
                        onClick={() => setValuacion(voltear(valuacion, w, k))}
                        className={`w-8 rounded border ${valuacion[w][k] ? "border-emerald-600 bg-emerald-50 text-emerald-700" : "border-red-300 bg-red-50 text-red-600"}`}
                      >
                        {valuacion[w][k] ? "V" : "F"}
                      </button>
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        <div>
          <span className={etiqueta}>4. Conexiones: ¿el mundo de la fila ve al de la columna?</span>
          <table className="border-collapse text-center font-mono text-sm">
            <thead>
              <tr>
                <th className="px-2 text-left text-xs text-slate-500">ve a →</th>
                {mundos.map((b) => (
                  <th key={b} className="px-2">w{b}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {mundos.map((a) => (
                <tr key={a}>
                  <td className="px-2 text-left font-semibold">w{a}</td>
                  {mundos.map((b) => (
                    <td key={b} className="px-2">
                      <input
                        type="checkbox"
                        checked={relaciones[a][b]}
                        onChange={() => setRelaciones(voltear(relaciones, a, b))}
                      />
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
          <p className="mt-1 font-mono text-xs text-slate-500">R = {`{ ${pares || "∅"} }`}</p>
        </div>

        <label className="block">
          <span className={etiqueta}>5. Fórmula</span>
          <input
            className="w-full rounded border border-slate-300 px-2 py-1.5 font-mono text-sm focus:border-slate-500 focus:outline-none"
            value={formula}
            onChange={(e) => setFormula(e.target.value)}
          />
          <span className="mt-1 block text-xs text-slate-500">[] es necesario, &lt;&gt; es posible</span>
        </label>

        <Teclado
          filas={teclados.mundos}
          onInsertar={(texto) => setFormula(formula + texto)}
          onBorrar={() => setFormula(formula.slice(0, -1))}
          onResolver={evaluar}
        />

        <button
          onClick={evaluar}
          disabled={enviado}
          className="rounded bg-slate-900 px-4 py-2 text-sm font-medium text-white hover:bg-slate-700 disabled:opacity-50"
        >
          {enviado ? "Evaluando..." : "Evaluar en todos los mundos"}
        </button>
      </div>

      <div className="space-y-3">
        <div className="flex items-baseline justify-between">
          <h2 className="text-sm font-semibold tracking-wide text-slate-700 uppercase">Tabla de mundos</h2>
          <button type="button" onClick={() => setAcumulado(vacio)} className="text-xs text-slate-500 hover:text-slate-900">
            Limpiar tabla
          </button>
        </div>

        <ResultadoMundos mundos={mundos} columnas={columnas} resaltada={actual.resaltada} trazas={actual.trazas} />
        <Detalles respuesta={respuesta} fallo={fallo} />
      </div>
    </section>
  );
}
