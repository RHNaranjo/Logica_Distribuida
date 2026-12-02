# Correr el código
* `./instalar.sh`
* Arrancar VM: `sudo brew services start socket_vmnet`
* Verificar VM: ls `"$(brew --prefix)/var/run/socket_vmnet"`
* Levantar todo: `./run.sh`

# Verificar
* kubectl get pods
* Página de lógica: `localhost:8000`
* Abrir Grafana (admin,admin): `localhost:3000`
* Reabrir la página: `make abrir`
* Reabrir Grafana: `make grafana`
* Reconstruir y reiniciar tras cambiar código: `make imagen` && `make reiniciar`
* Pruebas unitarias: `go vet ./... && go test -race ./...`

# Kube
* Deployments y ReplicaSets: `kubectl get deploy,rs`
* Services: `kubectl get svc`
* Pods de un módulo: `kubectl describe pods -l app=tablas`
* Logs de los 3 pods de un módulo: `kubectl logs -l app=tablas --tail=10 --prefix`
* Logs del middleware: `kubectl logs deploy/middleware --tail=10`
* Cambios en los pods en vivo: `kubectl get pods -l app=tablas -w`

# Escalamiento
* Tirar un pod: `make tirar MODULO=tablas N=#`
* Cambiar # pods: `kubectl scale deployment tablas --replicas=5`
* Apagar módulo completo: `kubectl scale deployment tablas --replicas=0`
* Reiniciar pods de un módulo: `kubectl rollout restart deployment/tablas`
* IPs de los pods: `kubectl get endpoints tablas`
* Descubrimiento por DNS: `kubectl exec deploy/middleware -- nslookup tablas`
* Balanceo entre pods: `for i in 1 2 3 4 5 6; do curl -si localhost:8000/api/tablas/salud | grep -i "^x-instancia"; done`
* Recorrido de una petición: `curl -si localhost:8000/api/tablas/salud | grep -i "^x-nodo"`
* Estado de todos los pods: `curl -s localhost:8000/api/estado`
* Errores al tirar un pod: `for i in $(seq 60); do curl -s -o /dev/null -w "%{http_code}\n" localhost:8000/api/tablas/salud; sleep 0.5; done | sort | uniq -c`

# Provocar errores
* Provocar un error 400: `curl -s -w " [%{http_code}]\n" -X POST localhost:8000/api/tablas/resolver -d '{"formula":"[]p"}'`
* Provocar un error 404: `curl -s -w " [%{http_code}]\n" localhost:8000/api/nada/salud`

* Probar mTLS: `kubectl port-forward deploy/tablas 9011:9011`
* Con certificado (SI): `grpcurl -cacert certs/ca.crt -cert certs/middleware.crt -key certs/middleware.key localhost:9011 list`
* Sin certificado (NO): `grpcurl -cacert certs/ca.crt localhost:9011 list`
* Sin TLS (NO): `grpcurl -plaintext localhost:9011 list`

# Kafka y Postgres
* Historial guardado: `curl -s "localhost:8000/api/tablas/historial?limite=3"`
* Postgres pod por registro: `kubectl exec deploy/postgres -- sh -c 'psql -U $POSTGRES_USER -d logica -c "select modulo, instancia, count(*) from historial group by 1, 2"'`
* Tópicos de Kafka: `kubectl exec deploy/kafka -- /opt/kafka/bin/kafka-topics.sh --bootstrap-server kafka:9092 --list`
* Particiones y LAG: `kubectl exec deploy/kafka -- /opt/kafka/bin/kafka-consumer-groups.sh --bootstrap-server kafka:9092 --describe --group historial-tablas`
* Generar una petición: `curl -si -X POST localhost:8000/api/tablas/resolver -d '{"formula":"p & q"}' | grep -i "^x-peticion"`

# Grafana
* Ver logs de un módulo (Loki): `{service_name="tablas"}`
* Seguir una petición (Loki): `{service_name=~"middleware|tablas"} |= "p42"`
* Ver errores (Loki): `{service_name="tablas"} |= "InvalidArgument"`
* Ver trazas (Tempo): `{ resource.service.name = "middleware" }`
* Resoluciones por módulo (Prometheus): `sum by (modulo) (rate(logica_resoluciones_total[1m]))`
* Resoluciones correctas vs rechazadas (Prometheus): `sum by (ok) (rate(logica_resoluciones_total[1m]))`

# Detener
* Conservar datos: `./stop.sh --pausar`
* Limpiar todo: `./stop.sh`
