// Lo que devuelve el módulo de deducción
type Revision = {
  numero: number;
  formula: string;
  regla: string;
  ok: boolean;
  detalle: string;
};

export type Verificacion = {
  valida: boolean;
  motivo: string;
  pasos: Revision[];
};

export function ResultadoDeduccion({ verificacion }: { verificacion: Verificacion }) {
  return (
    <div className="space-y-3">
      <p className="text-sm text-slate-600">
        Demostración{" "}
        <span className={`font-semibold ${verificacion.valida ? "text-emerald-700" : "text-red-600"}`}>
          {verificacion.valida ? "válida" : "inválida"}
        </span>
        : {verificacion.motivo}
      </p>

      <div className="max-h-96 overflow-auto rounded border border-slate-300">
        <table className="w-full border-collapse text-left text-sm">
          <thead className="sticky top-0 bg-slate-100">
            <tr>
              <th className="px-2 py-1.5">#</th>
              <th className="px-2 py-1.5">Fórmula</th>
              <th className="px-2 py-1.5">Regla</th>
              <th className="px-2 py-1.5"></th>
              <th className="px-2 py-1.5">Detalle</th>
            </tr>
          </thead>

          <tbody>
            {verificacion.pasos.map((p) => (
              <tr key={p.numero} className="border-t border-slate-200">
                <td className="px-2 py-1 font-mono">{p.numero}</td>
                <td className="px-2 py-1 font-mono">{p.formula}</td>
                <td className="px-2 py-1 font-mono">{p.regla}</td>
                <td className={`px-2 py-1 font-semibold ${p.ok ? "text-emerald-700" : "text-red-600"}`}>
                  {p.ok ? "✓" : "✗"}
                </td>
                <td className="px-2 py-1 text-xs text-slate-600">{p.detalle}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
