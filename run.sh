#!/usr/bin/env bash
# Hacer todo el proceso: instalar dependencias, encender la VM (QEMU o KVM) con minikube,
# construir la imagen, generar certificados, desplegar y abrir la página.
# Se puede correr varias veces; para apagar todo está stop.sh

# -E hace que el trap de ERR también aplique dentro de las funciones
set -Eeuo pipefail

# Trabajar desde la carpeta del script
cd "$(dirname "$0")"

VERDE='\033[0;32m'
AMARILLO='\033[1;33m'
ROJO='\033[0;31m'
SIN_COLOR='\033[0m'

log() {
  echo -e "${VERDE}==>${SIN_COLOR} $1"
}

advertir() {
  echo -e "${AMARILLO}==> AVISO:${SIN_COLOR} $1"
}

# Pistas para los tres fallos más comunes
trap 'echo -e "${ROJO}==> Algo falló.${SIN_COLOR} Pistas:
  - Falla socket_vmnet (Mac): sudo brew services start socket_vmnet
  - Error de otro driver al arrancar minikube: ./stop.sh y vuelve a correr ./run.sh
  - localhost:8080 connection refused: no hay clúster; revisa el paso anterior" >&2' ERR

# QEMU en Mac y KVM en Fedora
case "$(uname -s)" in
Darwin) DRIVER=qemu ;;
Linux) DRIVER=kvm2 ;;
*)
  echo "[ERROR] Sistema no soportado: $(uname -s)"
  exit 1
  ;;
esac

# Aquí se guardan los port-forward que quedan corriendo en segundo plano
mkdir -p .run

# Cerrar los port-forward de una corrida anterior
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

# Fallar con un mensaje claro si algo más usa el puerto local
puerto_libre() {
  if (exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null; then
    echo "[ERROR] El puerto $1 ya está en uso. Ciérralo y vuelve a correr ./run.sh"
    exit 1
  fi
}

# Abrir un port-forward en segundo plano: nombre, servicio y puerto
reenviar() {
  nohup kubectl port-forward "svc/$2" "$3:$3" >".run/$1.log" 2>&1 &
  echo $! >".run/$1.pid"
}

log "1/5 Instalando dependencias"
./instalar.sh

# Credenciales de ejemplo si no hay .env
if [ ! -f .env ]; then
  cp .env.example .env
  advertir "Se creó .env a partir de .env.example; cambia la contraseña si vas a usarlo en serio"
fi

log "2/5 Encendiendo la VM y minikube, construyendo la imagen y desplegando"
log "    (la primera vez tarda varios minutos: descarga la ISO y compila todo)"
detener_puertos
make todo DRIVER="$DRIVER"

log "3/5 Estado del clúster"
kubectl get pods

log "4/5 Abriendo los puertos locales"
puerto_libre 8000
puerto_libre 3000
reenviar gateway nginx-gateway 8000
reenviar grafana observabilidad 3000

# Esperar a que el gateway conteste a través del port-forward
for _ in $(seq 30); do
  curl -sf http://localhost:8000/salud >/dev/null && break
  sleep 1
done
curl -sf http://localhost:8000/salud >/dev/null

log "5/5 Listo"
echo
echo "  Página:   http://localhost:8000"
echo "  Grafana:  http://localhost:3000   (usuario admin, contraseña admin)"
echo "  Probar:   make tirar MODULO=tablas N=1     (tira pods; Kubernetes los recrea)"
echo "  Apagar:   ./stop.sh"
echo

# Abrir el navegador si se puede
if command -v open &>/dev/null; then
  open http://localhost:8000 || true
elif command -v xdg-open &>/dev/null; then
  xdg-open http://localhost:8000 || true
fi
