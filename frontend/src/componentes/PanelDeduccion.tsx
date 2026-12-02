import { useState, type ChangeEvent } from "react";

import { teclados } from "../teclados";
import { useResolver } from "../useResolver";
import { Detalles } from "./Detalles";
import { ResultadoDeduccion, type Verificacion } from "./ResultadoDeduccion";
import { Teclado } from "./Teclado";

// Las mismas reglas que reglas.go: cuántas referencias pide cada una y qué hace
const reglas: Record<string, { refs: number; patron: string }> = {
  PREMISA: { refs: 0, patron: "Premisa: una de las premisas de arriba" },
  MP: { refs: 2, patron: "Modus ponens: de A -> B y A se obtiene B" },
  MT: { refs: 2, patron: "Modus tollens: de A -> B y ~B se obtiene ~A" },
  SH: { refs: 2, patron: "Silogismo hipotético: de A -> B y B -> C se obtiene A -> C" },
  SD: { refs: 2, patron: "Silogismo disyuntivo: de A | B y ~A se obtiene B" },
  CONJ: { refs: 2, patron: "Conjunción: de A y B se obtiene A & B" },
  SIMP: { refs: 1, patron: "Simplificación: de A & B se obtiene A o B" },
  AD: { refs: 1, patron: "Adición: de A se obtiene A | B" },
  DN: { refs: 1, patron: "Doble negación: de ~~A se obtiene A, y al revés" },
  IU: { refs: 1, patron: "Instanciación universal: de ∀x Px se obtiene Pc" },
  IE: { refs: 1, patron: "Instanciación existencial: de ∃x Px se obtiene Pc, con c nueva" },
};

type Paso = { formula: string; regla: string; referencias: number[] };

// La demostración de ejemplo de la documentación
const pasosIniciales: Paso[] = [
  { formula: "p -> q", regla: "PREMISA", referencias: [] },
  { formula: "q -> r", regla: "PREMISA", referencias: [] },
  { formula: "p", regla: "PREMISA", referencias: [] },
  { formula: "q", regla: "MP", referencias: [1, 3] },
  { formula: "r", regla: "MP", referencias: [2, 4] },
];

const etiqueta = "mb-1 block text-xs font-semibold text-slate-700";
const selector = "max-w-32 rounded border border-slate-300 px-1 py-1 font-mono text-sm";
const quitar = "px-1 text-slate-400 hover:text-red-600";
const agregar = "mt-1 text-xs text-slate-600 hover:text-slate-900";

export function PanelDeduccion() {
  const [premisas, setPremisas] = useState(["p -> q", "q -> r", "p"]);
  const [conclusion, setConclusion] = useState("r");
  const [pasos, setPasos] = useState(pasosIniciales);
  const [activo, setActivo] = useState("conclusion"); // caja donde escribe el teclado
  const { respuesta, fallo, enviado, resultado, resolver } = useResolver<Verificacion>("deduccion");

  // Cambiar un paso sin modificar la lista original
  function cambiarPaso(i: number, cambios: Partial<Paso>) {
    setPasos(pasos.map((p, k) => (k === i ? { ...p, ...cambios } : p)));
  }

  // Escribir en una caja: "conclusion", "premisa-0" o "paso-3"
  function escribir(campo: string, cambio: (texto: string) => string) {
    const [tipo, n] = campo.split("-");
    const i = Number(n);

    if (tipo === "conclusion") setConclusion(cambio(conclusion));
    if (tipo === "premisa") setPremisas(premisas.map((p, k) => (k === i ? cambio(p) : p)));
    if (tipo === "paso" && pasos[i]) cambiarPaso(i, { formula: cambio(pasos[i].formula) });
  }

  // Valor, foco y cambios de cada caja de fórmula; la activa se marca en negro
  function caja(campo: string, valor: string) {
    return {
      value: valor,
      onFocus: () => setActivo(campo),
      onChange: (e: ChangeEvent<HTMLInputElement>) => escribir(campo, () => e.target.value),
      className: `w-full min-w-0 flex-1 rounded border px-2 py-1 font-mono text-sm focus:outline-none ${activo === campo ? "border-slate-900" : "border-slate-300"}`,
    };
  }

  // Pedir tantas referencias como necesite la regla, conservando las que ya estaban
  function cambiarRegla(i: number, regla: string) {
    const referencias = Array.from({ length: reglas[regla].refs }, (_, k) => pasos[i].referencias[k] ?? 0);
    cambiarPaso(i, { regla, referencias });
  }

  // Quitar un paso: las referencias a él se vacían y las posteriores bajan uno
  function quitarPaso(i: number) {
    const numero = i + 1;

    setPasos(
      pasos
        .filter((_, k) => k !== i)
        .map((p) => ({
          ...p,
          referencias: p.referencias.map((r) => (r === numero ? 0 : r > numero ? r - 1 : r)),
        })),
    );
  }

  function verificar() {
    if (enviado) return;

    resolver({
      premisas: premisas.map((p) => p.trim()).filter(Boolean),
      conclusion: conclusion.trim(),
      pasos,
    });
  }

  return (
    <section className="grid gap-6 lg:grid-cols-2">
      <div className="space-y-5">
        <div>
          <span className={etiqueta}>Premisas</span>
          <ul className="space-y-1">
            {premisas.map((premisa, i) => (
              <li key={i} className="flex items-center gap-1">
                <input {...caja(`premisa-${i}`, premisa)} />
                <button type="button" title="quitar premisa" onClick={() => setPremisas(premisas.filter((_, k) => k !== i))} className={quitar}>
                  ✕
                </button>
              </li>
            ))}
          </ul>
          <button type="button" onClick={() => setPremisas([...premisas, ""])} className={agregar}>
            + premisa
          </button>
        </div>

        <label className="block">
          <span className={etiqueta}>Conclusión</span>
          <input {...caja("conclusion", conclusion)} />
        </label>

        <div>
          <span className={etiqueta}>Pasos de la demostración</span>
          <ol className="space-y-2">
            {pasos.map((paso, i) => (
              <li key={i}>
                <div className="flex items-center gap-1">
                  <span className="w-6 shrink-0 text-right font-mono text-xs text-slate-500">{i + 1}.</span>
                  <input {...caja(`paso-${i}`, paso.formula)} />

                  <select value={paso.regla} onChange={(e) => cambiarRegla(i, e.target.value)} className={selector}>
                    {Object.keys(reglas).map((clave) => (
                      <option key={clave}>{clave}</option>
                    ))}
                  </select>

                  {/* Una lista por referencia, sólo con los pasos anteriores */}
                  {paso.referencias.map((ref, k) => (
                    <select
                      key={k}
                      value={ref}
                      onChange={(e) =>
                        cambiarPaso(i, { referencias: paso.referencias.map((r, j) => (j === k ? Number(e.target.value) : r)) })
                      }
                      className={selector}
                    >
                      <option value={0}>paso…</option>
                      {pasos.slice(0, i).map((anterior, j) => (
                        <option key={j} value={j + 1}>{`${j + 1}. ${anterior.formula}`}</option>
                      ))}
                    </select>
                  ))}

                  <button type="button" title="quitar paso" onClick={() => quitarPaso(i)} className={quitar}>
                    ✕
                  </button>
                </div>
                <p className="ml-7 text-xs text-slate-500">{reglas[paso.regla].patron}</p>
              </li>
            ))}
          </ol>
          <button
            type="button"
            onClick={() => setPasos([...pasos, { formula: "", regla: "PREMISA", referencias: [] }])}
            className={agregar}
          >
            + paso
          </button>
        </div>

        <Teclado
          filas={teclados.deduccion}
          onInsertar={(texto) => escribir(activo, (t) => t + texto)}
          onBorrar={() => escribir(activo, (t) => t.slice(0, -1))}
          onResolver={verificar}
        />

        <button
          onClick={verificar}
          disabled={enviado}
          className="rounded bg-slate-900 px-4 py-2 text-sm font-medium text-white hover:bg-slate-700 disabled:opacity-50"
        >
          {enviado ? "Verificando..." : "Verificar demostración"}
        </button>
      </div>

      <div className="space-y-3">
        <h2 className="text-sm font-semibold tracking-wide text-slate-700 uppercase">Respuesta</h2>
        <Detalles respuesta={respuesta} fallo={fallo} />
        {resultado && <ResultadoDeduccion verificacion={resultado} />}
      </div>
    </section>
  );
}
