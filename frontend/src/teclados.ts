// Lo que hay en cada teclado
export type Tecla = {
  muestra: string; // Lo que enseña el botón
  inserta?: string; // Lo que escribe el botón. Dice 'muestra' si hace falta
  accion?: "borrar" | "resolver";
  titulo?: string; // hover con el mouse
};

// Letras del teclado
const letras: Tecla[] = [
  { muestra: "A" },
  { muestra: "B" },
  { muestra: "C" },
  { muestra: "D" },
  { muestra: "E" },
  { muestra: "F" },
  { muestra: "X" },
  { muestra: "Y" },
  { muestra: "Z" },
];

// Variables en minúscula, como en las valuaciones de ejemplo
const variables: Tecla[] = [
  { muestra: "p" },
  { muestra: "q" },
  { muestra: "r" },
  { muestra: "s" },
  { muestra: "t" },
];

// Símbolos y conectores
const conectores: Tecla[] = [
  { muestra: "~", titulo: "negación" },
  { muestra: "&", inserta: " & ", titulo: "conjunción" },
  { muestra: "|", inserta: " | ", titulo: "disyunción" },
  { muestra: "→", inserta: " -> ", titulo: "condicional" },
  { muestra: "↔", inserta: " <-> ", titulo: "bicondicional" },
  { muestra: "(" },
  { muestra: ")" },
];

const acciones: Tecla[] = [
  { muestra: "⌫", accion: "borrar", titulo: "borrar el último carácter" },
  { muestra: "=", accion: "resolver", titulo: "resolver" },
];

// Filas de cada teclado; cada panel decide en qué caja escriben
export const teclados: Record<string, Tecla[][]> = {
  tablas: [variables, conectores, acciones],

  mundos: [
    variables,
    conectores,
    // Símbolos de lógica modal
    [
      { muestra: "□", inserta: "[]", titulo: "necesario" },
      { muestra: "◇", inserta: "<>", titulo: "posible" },
    ],
    acciones,
  ],

  deduccion: [
    variables,
    letras,
    conectores,
    [
      { muestra: "∀", titulo: "para todo" },
      { muestra: "∃", titulo: "existe" },
      { muestra: "x", titulo: "variable del cuantificador" },
    ],
    acciones,
  ],
};
