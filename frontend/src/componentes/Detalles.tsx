import type { Respuesta } from "../api";

type Props = {
  respuesta: Respuesta<unknown> | null;
  fallo: string | null;
};

// Cómo le fue a la última petición: código, tiempo, pod que respondió y recorrido
export function Detalles({ respuesta, fallo }: Props) {
  if (fallo) {
    return <p className="rounded border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700">{fallo}</p>;
  }

  if (!respuesta) {
    return <p className="text-sm text-slate-500">Todavía no has resuelto nada.</p>;
  }

  // Mensaje del módulo cuando rechaza la entrada
  const error = (respuesta.datos as { error?: string } | null)?.error;

  return (
    <div className="space-y-3">
      <dl className="grid grid-cols-2 gap-2 text-xs">
        <Dato etiqueta="Código" valor={String(respuesta.estado)} />
        <Dato etiqueta="Tiempo" valor={`${respuesta.ms} ms`} />
        <Dato etiqueta="Instancia" valor={respuesta.instancia ?? "-"} />
        <Dato etiqueta="Petición" valor={respuesta.peticion ?? "-"} />
      </dl>

      <p className="flex flex-wrap items-center gap-1 text-xs">
        {respuesta.recorrido.map((nodo, i) => (
          <span key={`${nodo}-${i}`} className="flex items-center gap-1">
            {i > 0 && <span className="text-red-600">→</span>}
            <span className="font-mono text-red-600">{nodo}</span>
          </span>
        ))}
      </p>

      {!respuesta.ok &&
        (error ? (
          <p className="rounded border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700">{error}</p>
        ) : (
          <pre className="max-h-80 overflow-auto rounded bg-slate-900 p-3 font-mono text-xs text-slate-100">
            {JSON.stringify(respuesta.datos, null, 2)}
          </pre>
        ))}
    </div>
  );
}

function Dato({ etiqueta, valor }: { etiqueta: string; valor: string }) {
  return (
    <div>
      <dt className="text-slate-500">{etiqueta}</dt>
      <dd className="font-mono text-slate-800">{valor}</dd>
    </div>
  );
}
