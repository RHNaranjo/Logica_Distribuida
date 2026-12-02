import { useState } from "react";

import { teclados } from "../teclados";
import { useResolver } from "../useResolver";
import { Detalles } from "./Detalles";
import { TablaVerdad, type Tabla } from "./TablaVerdad";
import { Teclado } from "./Teclado";

export function PanelTablas() {
  const [formula, setFormula] = useState("p & (q -> r)");
  const { respuesta, fallo, enviado, resultado, resolver } = useResolver<Tabla>("tablas");

  function resolverFormula() {
    if (!enviado) resolver({ formula });
  }

  return (
    <section className="grid gap-6 lg:grid-cols-2">
      <div className="space-y-4">
        <label className="block">
          <span className="mb-1 block text-xs font-semibold text-slate-700">Fórmula</span>
          <input
            className="w-full rounded border border-slate-300 px-2 py-1.5 font-mono text-sm focus:border-slate-500 focus:outline-none"
            value={formula}
            onChange={(e) => setFormula(e.target.value)}
          />
          <span className="mt-1 block text-xs text-slate-500">{"Operadores: ~ & | -> <->"}</span>
        </label>

        <Teclado
          filas={teclados.tablas}
          onInsertar={(texto) => setFormula(formula + texto)}
          onBorrar={() => setFormula(formula.slice(0, -1))}
          onResolver={resolverFormula}
        />

        <button
          onClick={resolverFormula}
          disabled={enviado}
          className="rounded bg-slate-900 px-4 py-2 text-sm font-medium text-white hover:bg-slate-700 disabled:opacity-50"
        >
          {enviado ? "Resolviendo..." : "Resolver"}
        </button>
      </div>

      <div className="space-y-3">
        <h2 className="text-sm font-semibold tracking-wide text-slate-700 uppercase">Respuesta</h2>
        <Detalles respuesta={respuesta} fallo={fallo} />
        {resultado && <TablaVerdad tabla={resultado} />}
      </div>
    </section>
  );
}
