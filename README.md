# Lógica Distribuida

Proyecto final de Cómputo Distribuido (Universidad Panamericana). Tres servicios de lógica
—**tablas de verdad**, **mundos posibles** (lógica modal) y **deducción natural**— corren como
microservicios en un clúster de Kubernetes (minikube dentro de una VM QEMU/KVM), con tres
réplicas cada uno, comunicación segura con **mTLS** y los tres pilares de la observabilidad
(**logs, métricas y trazas**) con OpenTelemetry y Grafana.

## Inicio rápido

```bash
./run.sh      # instala dependencias, enciende la VM, despliega todo y abre la página
./stop.sh     # apaga todo y limpia la computadora
```

`run.sh` hace todo el proceso (la primera vez tarda varios minutos: descarga la ISO de la VM
y compila la imagen) y al terminar deja corriendo dos `port-forward` en segundo plano:

| Qué            | Dirección               | Notas                                      |
| -------------- | ----------------------- | ------------------------------------------ |
| La página      | `http://localhost:8000` | tres pestañas, una por módulo, y el estado |
| Grafana        | `http://localhost:3000` | usuario `admin`, contraseña `admin`        |

Requisitos: **macOS** (Apple Silicon, con Homebrew) o **Fedora**. `run.sh` instala lo demás
(`instalar.sh`: QEMU, socket_vmnet, minikube, kubectl, openssl y grpcurl en Mac; libvirt/KVM en
Fedora) y en Mac pide la contraseña de administrador una vez para arrancar `socket_vmnet`.
La VM usa 6 GB de RAM y 4 CPUs.

`./stop.sh` pide confirmación y borra la VM (y con ella la base de datos y la imagen), los
certificados y los archivos temporales; en Mac detiene `socket_vmnet`. No desinstala nada de
Homebrew y conserva `.env`. Variantes: `./stop.sh --pausar` (sólo apaga la VM y conserva todo;
`./run.sh` la vuelve a encender), `./stop.sh -y` (sin preguntar) y `./stop.sh --purgar`
(además borra `~/.minikube`; ojo: afecta a todos tus perfiles de minikube).

## Arquitectura

```
Navegador ──:8000 (port-forward)──▶ nginx-gateway
                                      ├─ /      ──▶ frontend (:3000)
                                      └─ /api/  ──▶ middleware (:8080)
                                                      │ gRPC + mTLS · round_robin por DNS headless
              ┌───────────────────────────────────────┼─────────────────────────────┐
              ▼                                       ▼                             ▼
     tablas ×3 pods (:9011)                 mundos ×3 pods (:9001)        deduccion ×3 pods (:9021)
              └──────────────── publican el historial (Kafka) ──────────────────────┘
                                          ▼
                       kafka :9092  (tópico historial.<módulo>, 3 particiones)
                                          │ cada pod consume (grupo historial-<módulo>)
                                          ▼
                                 postgres :5432  (tabla historial)

 Todos los procesos Go ──OTLP/gRPC :4317──▶ observabilidad (OTel + Tempo + Prometheus + Loki + Grafana :3000)
```

| Componente                      | Qué hace                                                                                                   |
| ------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| `nginx-gateway`                 | Única puerta pública: `/api/` al middleware y todo lo demás al frontend. Su `nginx.conf` vive en un ConfigMap. |
| `frontend`                      | Sirve la página compilada (React + Vite + Tailwind) con un binario Go.                                     |
| `middleware`                    | Asigna un id a cada petición (`X-Peticion`), registra el log y traduce HTTP a gRPC balanceando entre pods. |
| `tablas`, `mundos`, `deduccion` | 3 pods cada uno (Deployment → ReplicaSet). Servidores gRPC con mTLS que publican cada resolución en Kafka. |
| `kafka`                         | Cola de eventos (`apache/kafka:3.8.0`, KRaft, un nodo). Un tópico por módulo con 3 particiones.           |
| `postgres`                      | Base única `logica` con disco persistente (PVC).                                                           |
| `observabilidad`                | `grafana/otel-lgtm`: colector OpenTelemetry, Tempo, Prometheus, Loki y Grafana en un solo pod.             |

Quince pods en total: 9 de módulos y uno de cada uno de los demás componentes.

**Cómo se conectan** (los detalles están en la documentación técnica):

- **Descubrimiento de servicios:** el DNS de Kubernetes. Cada módulo tiene un Service *headless*
  (`clusterIP: None`) que resuelve a las IPs de sus pods listos.
- **Balanceo:** del lado del cliente. El middleware abre `dns:///<módulo>:<puerto>` con la política
  `round_robin` y alterna entre los pods en cada llamada. Un Service normal mandaría todo al mismo
  pod, porque gRPC reutiliza una sola conexión HTTP/2. Los módulos cierran cada conexión a los 30 s
  (`MaxConnectionAge`) para que el cliente vuelva a preguntar al DNS y vea los pods nuevos.
- **Autocuración:** el ReplicaSet mantiene 3 pods por módulo; si uno muere, crea otro.
- **mTLS:** una CA propia (`certs.sh`) firma un certificado por servicio (`tablas`, `mundos`,
  `deduccion`, `middleware`). El servidor exige certificado de cliente y TLS 1.3. Sólo protege el
  gRPC entre el middleware y los módulos.
- **Historial:** cada resolución se publica en Kafka y un consumidor (en cada pod) la guarda en
  Postgres después de procesarla (*at least once*); `ON CONFLICT (evento_id) DO NOTHING` evita duplicados.

## Estructura del repositorio

```
cmd/            un main por ejecutable: tablas, mundos, deduccion, middleware, frontend
internal/       formula (parser y evaluador), kripke, modulos (controlador común y los 3 módulos),
                servidor, puerta, middleware, tlsx, rpc, historial, kafkax, basededatos,
                observabilidad, config, web
proto/          modulo.proto, el contrato gRPC compartido
db/init.sql     esquema de Postgres
k8s/            manifiestos de Kubernetes, uno por componente
frontend/       aplicación React
docs/           documentación técnica y diagramas
run.sh stop.sh instalar.sh Makefile Dockerfile certs.sh
```

Una sola imagen (`logica:local`) contiene los cinco binarios; el `command:` de cada Deployment
elige cuál corre.

## Comandos del `Makefile`

`run.sh` los usa todos; también se pueden correr por separado.

| Comando                            | Qué hace                                                                          |
| ---------------------------------- | --------------------------------------------------------------------------------- |
| `make cluster`                     | Enciende minikube en una VM (`DRIVER=qemu` por omisión; `DRIVER=kvm2` en Fedora)  |
| `make certificados`                | Genera la CA y los certificados en `certs/` (no sobrescribe los existentes)       |
| `make imagen`                      | Construye la imagen **dentro** de minikube                                        |
| `make desplegar`                   | Crea Secrets y ConfigMaps y aplica `k8s/`                                         |
| `make reiniciar`                   | Recrea los pods propios para que usen la imagen nueva                             |
| `make todo`                        | Todo lo anterior en orden y espera a que los Deployments estén disponibles        |
| `make abrir`                       | `port-forward` de la página a `localhost:8000`                                    |
| `make grafana`                     | `port-forward` de Grafana a `localhost:3000`                                      |
| `make tirar MODULO=<m> N=<1-3>`    | Borra N pods del módulo (`mundos`, `tablas` o `deduccion`) para ver la autocuración |

Después de cambiar código Go: `make imagen && make reiniciar`.

## Guía de pruebas

Con el sistema arriba (`./run.sh`). Cada prueba dice qué se espera ver.

### 1. Revisar el estado

```bash
kubectl get pods                 # 15 pods en Running (los módulos, 3 de cada uno)
kubectl get deploy,rs            # 9 Deployments; los ReplicaSets de los módulos en 3/3
                                 # (tras un `make reiniciar` quedan ReplicaSets viejos en 0/0: es normal)
kubectl get endpoints tablas     # 3 direcciones :9011 (los pods listos)
kubectl logs deploy/middleware --tail=5
kubectl logs -l app=tablas --tail=3 --prefix     # logs de los 3 pods de tablas
```

En la página, la pestaña **Inicio** muestra cada pod, su salud y cuántas peticiones atendió.

### 2. Probar los módulos

En la página, o por `curl` (todos devuelven `{"instancia": ..., "resultado": ...}`):

```bash
# Tablas de verdad: contingencia, 4 renglones (el único falso es p=V, q=F)
curl -s -X POST localhost:8000/api/tablas/resolver -d '{"formula":"p -> q"}'

# Mundos posibles: []p es falso en w0 y w2, y verdadero en w1
curl -s -X POST localhost:8000/api/mundos/resolver -d '{"num_mundos":"3","relaciones":"<0,0>, <0,1>, <1,2>, <2,1>","valuaciones":"{0 | p, q}, {1 | ~p, q}, {2 | p}","formula":"[]p"}'

# Deducción natural: "valida": true
curl -s -X POST localhost:8000/api/deduccion/resolver -d '{"premisas":["p -> q","q -> r","p"],"conclusion":"r","pasos":[{"formula":"p -> q","regla":"PREMISA"},{"formula":"q -> r","regla":"PREMISA"},{"formula":"p","regla":"PREMISA"},{"formula":"q","regla":"MP","referencias":[1,3]},{"formula":"r","regla":"MP","referencias":[2,4]}]}'
```

Pruebas negativas:

```bash
# Fórmula modal en tablas de verdad: 400
curl -s -w " [%{http_code}]\n" -X POST localhost:8000/api/tablas/resolver -d '{"formula":"[]p"}'

# Más de 10 variables: 400
curl -s -w " [%{http_code}]\n" -X POST localhost:8000/api/tablas/resolver -d '{"formula":"a & b & c & d & e & f & g & h & i & j & k"}'

# Módulo inexistente: 404
curl -s -w " [%{http_code}]\n" localhost:8000/api/nada/salud
```

Para ver una demostración **inválida**, cambia `MP` por `MT` en el paso 4: la respuesta trae
`"valida": false` y el detalle `MT no aplica: de A -> B y ~B se obtiene ~A`.

### 3. Ver el balanceo

```bash
for i in 1 2 3 4 5 6; do curl -si localhost:8000/api/tablas/salud | grep -i "^x-instancia"; done
```

Esperado: tres nombres de pod distintos que se repiten en orden (`round_robin`). El recorrido
completo viaja en el header `X-Nodo`: `nginx-gateway, middleware, <pod>`.

### 4. Tirar pods y montar otros (autocuración y escalado)

En una terminal, mirar los pods; en otra, tirar:

```bash
kubectl get pods -l app=tablas -w
make tirar MODULO=tablas N=1
```

Esperado: un pod pasa a `Terminating` y el ReplicaSet crea otro (`ContainerCreating` →
`Running`) en pocos segundos. `make tirar MODULO=tablas N=3` tira los tres: durante unos 15 s las
peticiones a `tablas` responden `503` mientras los nuevos pasan la sonda *readiness*, y los otros
módulos siguen funcionando.

Sin errores al tirar uno (con este ciclo corriendo, tirar un pod desde otra terminal):

```bash
for i in $(seq 60); do curl -s -o /dev/null -w "%{http_code}\n" localhost:8000/api/tablas/salud; sleep 0.5; done | sort | uniq -c
```

Esperado: `60 200` (el balanceo evita al pod caído).

Escalar (montar más pods):

```bash
kubectl scale deployment tablas --replicas=5
kubectl get pods -l app=tablas
kubectl scale deployment tablas --replicas=3
```

Esperado: 5 pods; en la página aparecen y empiezan a recibir tráfico en unos 30 s.

### 5. Comprobar mTLS

Un pod de tablas se alcanza con `port-forward` (en otra terminal; va a **un solo** pod y se
cierra si ese pod muere):

```bash
kubectl port-forward deploy/tablas 9011:9011
```

```bash
# Con certificado de cliente firmado por la CA: funciona y lista los servicios
grpcurl -cacert certs/ca.crt -cert certs/middleware.crt -key certs/middleware.key localhost:9011 list

# Llamar a Resolver directamente
grpcurl -cacert certs/ca.crt -cert certs/middleware.crt -key certs/middleware.key \
  -d '{"formula":"p | ~p"}' localhost:9011 logica.Modulo/Resolver
```

Pruebas negativas (las tres deben **fallar** en el handshake):

```bash
# Sin certificado de cliente
grpcurl -cacert certs/ca.crt localhost:9011 list

# Sin TLS
grpcurl -plaintext localhost:9011 list

# Con un certificado que no firmó nuestra CA
openssl req -x509 -newkey rsa:2048 -nodes -keyout /tmp/falsa.key -out /tmp/falsa.crt -days 1 -subj "/CN=intruso"
grpcurl -cacert certs/ca.crt -cert /tmp/falsa.crt -key /tmp/falsa.key localhost:9011 list
```

El log del pod registra quién llamó: `kubectl logs -l app=tablas --tail=3 | grep cliente=middleware`.

### 6. Historial (Kafka y Postgres)

```bash
# Historial leído de Postgres a través del middleware
curl -s "localhost:8000/api/tablas/historial?limite=3"

# Qué pod guardó cada resolución
kubectl exec deploy/postgres -- sh -c 'psql -U $POSTGRES_USER -d logica -c "select modulo, instancia, count(*) from historial group by 1, 2"'

# Tópicos y reparto de particiones entre los pods
kubectl exec deploy/kafka -- /opt/kafka/bin/kafka-topics.sh --bootstrap-server kafka:9092 --list
kubectl exec deploy/kafka -- /opt/kafka/bin/kafka-consumer-groups.sh --bootstrap-server kafka:9092 --describe --group historial-tablas
```

Esperado: filas de varias instancias del mismo módulo (todas comparten la base), los tópicos
`historial.deduccion`, `historial.mundos` y `historial.tablas`, y `LAG` en `0`.

### 7. Observabilidad (Grafana)

`make grafana` (o la dirección que dejó `run.sh`) y entrar a `http://localhost:3000`
(`admin` / `admin`). Genera algunas resoluciones y abre **Explore**. Cada herramienta tiene su papel:

| Herramienta    | Qué es                                                        | Pilar    |
| -------------- | ------------------------------------------------------------- | -------- |
| **Grafana**    | La interfaz web. No guarda datos; sólo los muestra y consulta | —        |
| **Loki**       | Base de datos de logs                                         | Logs     |
| **Tempo**      | Base de datos de trazas                                       | Trazas   |
| **Prometheus** | Base de datos de métricas                                     | Métricas |
| **Colector OTel** | Recibe todo por OTLP (puerto 4317) y lo reparte a las tres | —        |

En *Explore*, elegir la fuente de datos en el selector de arriba:

| Fuente         | Consulta                                                   | Qué se ve                                              |
| -------------- | ---------------------------------------------------------- | ------------------------------------------------------ |
| **Loki**       | `{service_name="tablas"}`                                  | los logs de los pods de tablas                         |
| **Loki**       | `{service_name="middleware"} \|= "petición HTTP"`          | una línea por petición HTTP, con su `peticion` (p17…)  |
| **Prometheus** | `sum by (modulo) (rate(logica_resoluciones_total[1m]))`    | resoluciones por segundo de cada módulo                |
| **Prometheus** | `sum by (ok) (rate(logica_resoluciones_total[1m]))`        | correctas (`true`) contra rechazadas (`false`)         |
| **Tempo**      | `{ resource.service.name = "middleware" }` (TraceQL)       | las trazas; abrir una: middleware → cliente gRPC → pod |

Los logs de las capas de entrada llevan el `trace_id`: desde una línea de Loki se salta a su traza
en Tempo. Para generar un error visible, resuelve `[]p` en tablas y busca la línea con
`codigo=InvalidArgument`. `kubectl logs` muestra el mismo texto que Loki.

Límite conocido: la traza no continúa por Kafka (publicar → consumir → guardar no aparece en ella).

### 8. Pruebas automáticas

```bash
go vet ./... && go test -race ./...
```

Esperado: `ok` en `formula`, `tablas`, `mundos` y `deduccion`. `-race` importa porque el módulo
de mundos evalúa cada mundo en su propia gorutina.

## Contratos

**gRPC** (`proto/modulo.proto`): los tres módulos cumplen el mismo servicio; la entrada y la
salida son JSON libre (`google.protobuf.Struct`), así cada módulo conserva su formato. Cada pod
expone además la salud estándar (`grpc.health.v1.Health`) y la reflexión, para que `grpcurl`
descubra los servicios sin el `.proto`.

```proto
service Modulo {
  rpc Resolver(google.protobuf.Struct) returns (google.protobuf.Struct);
  rpc Historial(PeticionHistorial) returns (google.protobuf.ListValue);
}
```

Para regenerar `internal/rpc/` tras cambiar el `.proto`:

```bash
protoc --go_out=. --go_opt=module=logica --go-grpc_out=. --go-grpc_opt=module=logica proto/modulo.proto
```

**HTTP** (lo único que ve el navegador, siempre a través de `localhost:8000`):

| Ruta                              | Qué hace                                                  |
| --------------------------------- | --------------------------------------------------------- |
| `POST /api/{modulo}/resolver`     | Resuelve la entrada del módulo                            |
| `GET /api/{modulo}/historial`     | Últimos registros (`?limite=`, 20 por omisión, máx. 200)  |
| `GET /api/{modulo}/salud`         | Salud de un pod del módulo                                |
| `GET /api/estado`                 | Cada pod de cada módulo, si está sano y cuántas atendió   |

Los errores gRPC se traducen: `InvalidArgument` → 400, `Unimplemented` → 501, `Unavailable` → 503,
`DeadlineExceeded` → 504, otro → 502. Cada respuesta lleva `X-Peticion`, `X-Instancia` y `X-Nodo`.

## La lógica

Los tres módulos comparten un solo analizador de fórmulas (`internal/formula`).

| Símbolo | Significado | Símbolo | Significado          |
| ------- | ----------- | ------- | -------------------- |
| `~`     | negación    | `[]`    | necesario (□)        |
| `&`     | conjunción  | `<>`    | posible (◇)          |
| `\|`    | disyunción  | `∀x`    | para todo            |
| `->`    | condicional | `∃x`    | existe               |
| `<->`   | bicondicional |       |                      |

De menor a mayor precedencia: `<->`, `->`, `|`, `&` y los unarios. El condicional asocia a la derecha.

- **Tablas de verdad:** 2ⁿ renglones (máximo 10 variables), una columna por subfórmula, y la
  clasificación: tautología, contradicción o contingencia.
- **Mundos posibles:** modelo de Kripke ⟨W, R, V⟩ (hasta 20 mundos). La fórmula se evalúa en todos
  los mundos a la vez, una gorutina por mundo. Sin sucesores, `[]φ` es verdadera y `<>φ` falsa;
  una variable que no se declara verdadera en un mundo es falsa.
- **Deducción natural:** *verifica* una demostración (no la busca). Reglas: MP, MT, SH, SD, CONJ,
  SIMP, AD, DN, IU e IE (IE exige una constante nueva). Un predicado es una mayúscula seguida de su
  argumento (`Hsocrates`). Cada paso se reporta por separado.

## Solución de problemas

| Síntoma                                                        | Causa y arreglo                                                                              |
| -------------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| `connection to the server localhost:8080 was refused`          | No hay clúster encendido. `./run.sh`, o `minikube start` si sólo estaba pausado              |
| `Failed to connect to ".../socket_vmnet"` al arrancar (Mac)    | `socket_vmnet` no corre: `sudo brew services start socket_vmnet`                             |
| `minikube start` se queja de otro driver                       | El perfil se creó con otro driver: `./stop.sh` y `./run.sh`                                  |
| `Unable to query local socket address` (QEMU)                  | `minikube stop` y luego `minikube start`                                                     |
| Pod en `ErrImageNeverPull`                                     | La imagen no está dentro de minikube: `make imagen`                                          |
| Cambié código y no pasa nada                                   | Con el mismo tag `:local` Kubernetes no ve cambios: `make imagen && make reiniciar`         |
| `kubectl get endpoints <x>` sale `<none>`                      | El `selector` del Service no coincide con las `labels` del pod                               |
| `x509: certificate is valid for X, not Y`                      | El nombre al que se conecta no está en el SAN: revisar `certs.sh`                            |
| Cambié los certificados y los pods siguen con los viejos       | `rm -rf certs && make certificados secretos reiniciar`                                       |
| `address already in use` al abrir un puerto                    | Un `port-forward` viejo: `pkill -f "kubectl port-forward"` o `./stop.sh --pausar`            |
| Pods en `Unknown` o `0/1` tras `minikube start`                | Es normal hasta un minuto                                                                    |
| Cambié `db/init.sql` y no se refleja                           | `init.sql` sólo corre con el volumen vacío: borrar el PVC (`kubectl delete pvc postgres-datos`) |
| El `port-forward` se cae solo                                  | Va a **un** pod; si ese pod se reinicia, se corta. Volver a correr `make abrir`              |
| Grafana vacío                                                  | Revisar `OTEL_EXPORTER_OTLP_ENDPOINT` en los pods y que el pod `observabilidad` esté `1/1`   |

## Decisiones y límites

- Se distribuye por **replicación**, no por partición: los módulos no tienen estado, y el estado
  vive en la base compartida; por eso cualquier réplica puede atender cualquier petición.
- minikube es un clúster de **un solo nodo**: la autocuración cubre la caída de un pod, no la de la máquina.
- Middleware, gateway, Kafka y Postgres tienen **una sola réplica** (puntos únicos de falla). El
  middleware guarda en memoria cuántas peticiones atendió cada pod.
- mTLS cubre sólo el gRPC entre el middleware y los módulos. nginx → middleware, Kafka, Postgres y
  el colector de OpenTelemetry van sin cifrar dentro del clúster.
- La publicación en Kafka es síncrona: un Kafka caído añade hasta 3 s a cada respuesta, aunque la
  resolución se contesta igual.
- El pod de observabilidad y el de Kafka no tienen disco: sus datos se pierden al reiniciarlos.
- La lista de módulos está fija en `cmd/middleware/main.go`; agregar uno exige editarla, además de
  `certs.sh`, el `Makefile` y un YAML.
- El escalado es manual (`kubectl scale`); no hay autoescalado.

## Historia del proyecto

El proyecto empezó como un CRUD de silogismos, pasó a una calculadora de mundos posibles
distribuida y, a partir de la rúbrica del profesor, se reestructuró en tres servicios replicados.
La primera versión funcional usaba docker compose, un balanceador nginx para gRPC y Consul
como service discovery; en Kubernetes, el DNS del clúster reemplazó a Consul y al balanceador.
Esa versión sigue disponible con `git checkout entrega-compose`.
