#!/usr/bin/env bash
# Detener el sistema y dejar la computadora limpia.
#
#   ./stop.sh            borra la VM, los certificados y los temporales (pide confirmación)
#   ./stop.sh -y         igual, sin preguntar
#   ./stop.sh --pausar   sólo apaga la VM; se conserva todo y run.sh la vuelve a encender
#   ./stop.sh --purgar   además borra ~/.minikube (la próxima vez descarga la ISO otra vez)
#
# Nunca desinstala nada de Homebrew y conserva el archivo .env

set -euo pipefail

# Trabajar desde la carpeta del script
cd "$(dirname "$0")"

VERDE='\033[0;32m'
AMARILLO='\033[1;33m'
SIN_COLOR='\033[0m'

log() {
  echo -e "${VERDE}==>${SIN_COLOR} $1"
}

advertir() {
  echo -e "${AMARILLO}==> AVISO:${SIN_COLOR} $1"
}

PAUSAR=0
PURGAR=0
PREGUNTAR=1

for argumento in "$@"; do
  case "$argumento" in
  -y) PREGUNTAR=0 ;;
  --pausar) PAUSAR=1 ;;
  --purgar) PURGAR=1 ;;
  *)
    echo "Uso: ./stop.sh [-y] [--pausar] [--purgar]"
    exit 1
    ;;
  esac
done

# Cerrar los port-forward que dejó run.sh
detener_puertos() {
  for archivo in .run/*.pid; do
    [ -f "$archivo" ] || continue

    # Confirmar que el número sigue siendo un port-forward y no otro proceso
    if ps -p "$(cat "$archivo")" -o command= 2>/dev/null | grep -q "port-forward"; then
      kill "$(cat "$archivo")" 2>/dev/null || true
    fi

    rm -f "$archivo"
  done
}

log "Cerrando los port-forward"
detener_puertos

# Pausar: la VM se apaga pero conserva Postgres, la imagen y los certificados
if [ "$PAUSAR" = 1 ]; then
  log "Apagando la VM de minikube (los datos se conservan)"
  minikube stop
  log "Listo. ./run.sh la vuelve a encender"
  exit 0
fi

echo
echo "Se va a borrar:"
echo "  - la VM de minikube y todo lo que tiene dentro (la base de datos y la imagen logica:local)"
echo "  - certs/ (se generan de nuevo en la próxima corrida) y .run/"
if [ "$(uname -s)" = "Darwin" ]; then
  echo "  - se detiene el servicio socket_vmnet (pide la contraseña de administrador)"
fi
if [ "$PURGAR" = 1 ]; then
  advertir "--purgar borra ~/.minikube completo, incluidos otros perfiles de minikube que tengas"
fi
echo

if [ "$PREGUNTAR" = 1 ]; then
  read -r -p "¿Continuar? [s/N] " respuesta
  case "$respuesta" in
  s | S) ;;
  *)
    echo "Cancelado"
    exit 0
    ;;
  esac
fi

log "Borrando la VM de minikube"
if [ "$PURGAR" = 1 ]; then
  minikube delete --purge
else
  minikube delete
fi

log "Borrando certificados y archivos temporales"
rm -rf certs .run

# Sólo en Mac y sólo si el servicio está corriendo
if [ "$(uname -s)" = "Darwin" ] && command -v brew &>/dev/null; then
  if [ -S "$(brew --prefix)/var/run/socket_vmnet" ]; then
    log "Deteniendo socket_vmnet"
    sudo brew services stop socket_vmnet
  fi
fi

log "Listo. Para volver a empezar: ./run.sh"
