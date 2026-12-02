// Lo que devuelve el módulo de mundos
export type Columna = { formula: string; valores: boolean[] }; // un valor por mundo

export type Evaluacion = {
  formula: string;
  columnas: Columna[]; // la última es la fórmula completa
  trazas: string[][]; // una por mundo
};

type Props = {
  mundos: number[];
  columnas: Columna[];
  resaltada: string; // columna de la última fórmula pedida
  trazas: string[][];
};

// Tabla de mundos × subfórmulas que crece con cada fórmula
export function ResultadoMundos({ mundos, columnas, resaltada, trazas }: Props) {
  return (
    <div className="space-y-3">
      <div className="overflow-auto rounded border border-slate-300">
        <table className="w-full border-collapse text-center font-mono text-sm">
          <thead className="bg-slate-100">
            <tr>
              <th className="border-b border-slate-300 px-3 py-1.5">Mundo</th>
              {columnas.map((c) => (
                <th
                  key={c.formula}
                  className={`border-b border-l border-slate-300 px-3 py-1.5 whitespace-nowrap ${c.formula === resaltada ? "bg-slate-200" : ""}`}
                >
                  {c.formula}
                </th>
              ))}
            </tr>
          </thead>

          <tbody>
            {mundos.map((w) => (
              <tr key={w} className="odd:bg-white even:bg-slate-50">
                <td className="px-3 py-1 font-semibold">w{w}</td>
                {columnas.map((c) => (
                  <td
                    key={c.formula}
                    className={`border-l border-slate-200 px-3 py-1 ${c.formula === resaltada ? `font-semibold ${c.valores[w] ? "text-emerald-700" : "text-red-600"}` : ""}`}
                  >
                    {c.valores[w] ? "V" : "F"}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {/* Por qué salió así la última fórmula: un desplegable por mundo */}
      {trazas.map((traza, w) => (
        <details key={w} className="text-xs">
          <summary className="cursor-pointer text-slate-600">
            Traza de <span className="font-mono">{resaltada}</span> en w{w}
          </summary>
          <pre className="mt-1 max-h-60 overflow-auto rounded bg-slate-900 p-3 font-mono text-slate-100">
            {traza.join("\n")}
          </pre>
        </details>
      ))}
    </div>
  );
}
