# qemu para Mac y kvm2 para Fedora 
DRIVER ?= qemu

# Arrancar en VM
cluster:
ifeq ($(DRIVER),qemu)
	minikube start --driver=qemu --network=socket_vmnet --memory=6g --cpus=4
else 
	minikube start --driver=$(DRIVER) --memory=6g --cpus=4
endif

# Actualizar secret y configmap
# Crear o actualizar el Secret y el ConfigMap a partir de los archivos del repo
config:
	kubectl create secret generic postgres-secreto --from-env-file=.env --dry-run=client -o yaml | kubectl apply -f -
	kubectl create configmap postgres-init --from-file=db/init.sql --dry-run=client -o yaml | kubectl apply -f -

# Generar los certificados en certs/ usando certs.sh
certificados:
	./certs.sh

# Crear o actualizar un Secret con el certificado de cada servicio
secretos:
	for s in tablas mundos deduccion middleware; do \
		kubectl create secret generic $$s-tls \
			--from-file=tls.crt=certs/$$s.crt \
			--from-file=tls.key=certs/$$s.key \
			--from-file=ca.crt=certs/ca.crt \
			--dry-run=client -o yaml | kubectl apply -f - ; \
	done

# Aplicar todos los archivos dentro de k8s/ para desplegar 
desplegar: config secretos
	kubectl apply -f k8s/

# Construir la imagen en minikube 
imagen:
	minikube image build -t logica:local .

# Recrear los pods que usan la imagen logica:local
reiniciar:
	kubectl rollout restart deployment/tablas deployment/mundos deployment/deduccion deployment/middleware deployment/frontend

# Borrar N pods de un módulo para ver cómo el ReplicaSet los recrea
# Uso: make tirar MODULO=tablas N=2
MODULO ?=
N ?= 1

tirar:
	@case "$(MODULO)" in mundos|tablas|deduccion) ;; *) echo "Uso: make tirar MODULO=<mundos|tablas|deduccion> N=<1-3>"; exit 1 ;; esac
	@case "$(N)" in 1|2|3) ;; *) echo "N debe ser 1, 2 o 3 (cada módulo tiene 3 pods)"; exit 1 ;; esac
	@lista=$$(kubectl get pods -l app=$(MODULO) --no-headers) || exit 1; \
	pods=$$(printf '%s\n' "$$lista" | awk '$$3 == "Running" { print "pod/" $$1 }' | head -n $(N)); \
	if [ -z "$$pods" ]; then echo "No hay pods de $(MODULO) en Running"; exit 1; fi; \
	echo "Tirando:" $$pods; \
	kubectl delete --wait=false $$pods; \
	echo; \
	kubectl get pods -l app=$(MODULO); \
	echo; \
	echo "Para verlos reaparecer: kubectl get pods -l app=$(MODULO) -w"

# Abrir grafana en localhost:3000
grafana:
	kubectl port-forward svc/observabilidad 3000:3000

# Abrir la página en localhost:8000
abrir:
	kubectl port-forward svc/nginx-gateway 8000:8000

# Todo desde cero: clúster, certificados, imagen y despliegue
todo: cluster certificados imagen desplegar reiniciar
	kubectl wait --for=condition=available deployment --all --timeout=5m
