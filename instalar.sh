#!/usr/bin/env bash
# Instalar lo necesario y levantar todo el sistema en minikube

# Detenerse en el primer error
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

case "$(uname -s)" in
Darwin)
  log "macOS detectado"

  if ! command -v brew &>/dev/null; then
    echo "[ERROR] Hace falta Homebrew: https://brew.sh"
    exit 1
  fi

  # QEMU para la VM, socket_vmnet para su red
  brew install qemu socket_vmnet minikube kubectl openssl grpcurl

  # La red de la VM necesita root
  sudo brew services start socket_vmnet
  DRIVER=qemu
  ;;

Linux)
  if ! grep -q '^ID=fedora' /etc/os-release; then
    echo "[ERROR] En Linux sólo se soporta Fedora"
    exit 1
  fi

  log "Fedora detectado"

  # libvirt y KVM, como el Vagrantfile de la clase
  sudo dnf install -y @virtualization make openssl curl
  sudo systemctl enable --now libvirtd

  # minikube y kubectl no vienen en los repositorios de Fedora
  case "$(uname -m)" in
  x86_64) ARQ=amd64 ;;
  aarch64) ARQ=arm64 ;;
  *)
    echo "[ERROR] Arquitectura no soportada: $(uname -m)"
    exit 1
    ;;
  esac

  if ! command -v minikube &>/dev/null; then
    log "Instalando minikube..."
    curl -fsSLo /tmp/minikube "https://storage.googleapis.com/minikube/releases/latest/minikube-linux-${ARQ}"
    sudo install /tmp/minikube /usr/local/bin/minikube
  fi

  if ! command -v kubectl &>/dev/null; then
    log "Instalando kubectl..."
    curl -fsSLo /tmp/kubectl "https://dl.k8s.io/release/$(curl -fsSL https://dl.k8s.io/release/stable.txt)/bin/linux/${ARQ}/kubectl"
    sudo install /tmp/kubectl /usr/local/bin/kubectl
  fi

  # El grupo nuevo sólo cuenta en una sesión nueva
  if ! id -nG | grep -qw libvirt; then
    sudo usermod -aG libvirt "$USER"
    advertir "Se agregó $USER al grupo libvirt. Cierra sesión, vuelve a entrar y corre ./instalar.sh otra vez"
    exit 0
  fi

  DRIVER=kvm2
  ;;

*)
  echo "[ERROR] Sistema no soportado: $(uname -s)"
  exit 1
  ;;
esac

# Credenciales de ejemplo si no hay .env
if [ ! -f .env ]; then
  cp .env.example .env
  advertir "Se creó .env a partir de .env.example"
fi

log "Levantando el clúster y desplegando (la primera vez tarda varios minutos)..."
make todo DRIVER="$DRIVER"

log "Listo. Corre 'make abrir' y entra a http://localhost:8000"
log "Grafana: 'make grafana' y http://localhost:3000 (admin / admin)"
