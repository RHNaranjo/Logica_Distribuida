#!/usr/bin/env bash
# Instalar las dependencias. No levanta nada: para eso está run.sh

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

  # La red de la VM necesita root; sólo se pide si el servicio no está corriendo
  SOCKET="$(brew --prefix)/var/run/socket_vmnet"
  if [ ! -S "$SOCKET" ]; then
    log "Arrancando socket_vmnet (pide la contraseña de administrador)"
    sudo brew services start socket_vmnet

    # El socket aparece unos segundos después
    for _ in $(seq 10); do
      [ -S "$SOCKET" ] && break
      sleep 1
    done
  fi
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

  # El grupo nuevo sólo cuenta en una sesión nueva; se sale con error
  # para que run.sh no siga con un usuario que todavía no puede usar libvirt
  if ! id -nG | grep -qw libvirt; then
    sudo usermod -aG libvirt "$USER"
    advertir "Se agregó $USER al grupo libvirt. Cierra sesión, vuelve a entrar y corre ./run.sh otra vez"
    exit 1
  fi
  ;;

*)
  echo "[ERROR] Sistema no soportado: $(uname -s)"
  exit 1
  ;;
esac

log "Dependencias listas"
