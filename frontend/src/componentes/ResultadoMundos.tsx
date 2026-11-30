// Lo que devuelve el módulo de mundos
export type Evaluacion = {
  formula: string;
  mundo: number;
  resultado: boolean;
  verdadera_en: number[];
  traza: string[];
};

export function ResultadoMundos({ evaluacion }: { evaluacion: Evaluacion }) {
  return (
    <div className="space-y-3">
      <p className="text-sm text-slate-600">
        <span className="font-mono">{evaluacion.formula}</span> en el mundo {evaluacion.mundo}:{" "}
        <span className={`font-semibold ${evaluacion.resultado ? "text-emerald-700" : "text-red-600"}`}>
          {evaluacion.resultado ? "verdadera" : "falsa"}
        </span>
      </p>

      <p className="text-xs text-slate-500">
        Verdadera en los mundos:{" "}
        <span className="font-mono">
          {evaluacion.verdadera_en.length > 0 ? evaluacion.verdadera_en.join(", ") : "ninguno"}
        </span>
      </p>

      {/* La sangría de cada renglón ya viene en el texto */}
      <pre className="max-h-80 overflow-auto rounded bg-slate-900 p-3 font-mono text-xs text-slate-100">
        {evaluacion.traza.join("\n")}
      </pre>
    </div>
  );
}
