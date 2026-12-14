<p align="center">
  <img src="openobserve/logo.png" alt="OpenObserve & Syslog ASUS para Home Assistant" width="380">
</p>

# OpenObserve & Syslog ASUS — Repositorio de Complementos para Home Assistant

![amd64](https://img.shields.io/badge/amd64-yes-green)
![aarch64](https://img.shields.io/badge/aarch64-yes-green)

Este repositorio unifica dos complementos (*Add-ons*) diseñados para trabajar de forma conjunta en **Home Assistant OS** o **Supervised**, permitiendo desplegar tanto el servidor central de observabilidad como el colector de registros específico para routers ASUS:

1. **OpenObserve (`openobserve`):** Plataforma de observabilidad todo en uno para almacenar, consultar mediante SQL y graficar logs, métricas y trazas.
2. **Syslog ASUS -> OpenObserve (`syslog_openobserve`):** Colector ligero basado en **Fluent Bit** que recibe eventos Syslog (UDP/TCP) desde routers **ASUS** (Asuswrt y Asuswrt-Merlin) y los envía estructurados en formato JSON hacia OpenObserve.

---

## Instalación rápida del repositorio


<p align="center">
  <a href="https://my.home-assistant.io/redirect/supervisor_add_addon_repository/?repository_url=https%3A%2F%2Fgithub.com%2FDIAZGZA%2FSyslog-ASUS---OpenObserve">
    <img src="https://my.home-assistant.io/badges/supervisor_add_addon_repository.svg" alt="Abrir en Home Assistant">
  </a>
</p>


### Instalación manual

1. En Home Assistant, abre **Ajustes** -> **Complementos** -> **Tienda de complementos**.
2. Pulsa el menú superior derecho (**⋮**) -> **Repositorios** y añade la URL:
   ```text
   https://github.com/DIAZGZA/Syslog-ASUS---OpenObserve
   ```
3. Cierra la ventana y verás disponibles ambos complementos en la tienda para instalarlos.

---

## 1. Complemento: OpenObserve

Despliega un nodo local de [OpenObserve](https://github.com/openobserve/openobserve) dentro de Home Assistant, integrando sus datos dentro de las copias de seguridad del sistema.

* **Puertos de ingestión:** OTLP/HTTP y panel web en el puerto `5080`; OTLP/gRPC en el puerto `5081`.
* **Requisitos:** Arquitectura `amd64` o `aarch64` (como Raspberry Pi 4/5 con sistema de 64 bits). Se recomienda asignar al menos 1 GB de RAM disponible, ya que utiliza tablas en memoria.
* **Limitaciones conocidas:** No utiliza *Ingress* (se accede desde `http://<IP-DE-HA>:5080`) ni cifra el tráfico por TLS de forma nativa.
* **Más detalles:** Consulta la [documentación interna de OpenObserve](openobserve/DOCS.md).

---



## 2. Complemento: OpenObserve-Enterprise


<p align="center">
  <img src="https://raw.githubusercontent.com/DIAZGZA/Syslog-ASUS---OpenObserve/main/openobserve-enterprise/logo.png" alt="Logo" width="400">
</p>




## Características de la Edición Enterprise (Nivel Gratuito 50 GB/día)

Además de todas las funciones base de la versión Open Source (SQL, PromQL, dashboards personalizados, alertas y compresión columnar Parquet), esta edición desbloquea las siguientes capacidades avanzadas:

### 1. Inteligencia Artificial y Análisis Avanzado
* **Detección de Patrones de Logs (*Log Patterns*):** Agrupación automática de mensajes similares y detección de anomalías en tiempo real.
* **Correlación Automática:** Vinculación directa entre logs, métricas y trazas relacionadas.
* **Gestión de Incidentes:** Creación y seguimiento estructurado de incidentes a partir de alertas disparadas.
* **Asistente SRE Agent y Autobot:** Diagnóstico de causa raíz (RCA) asistido por IA sobre tus señales de observabilidad.

### 2. Rendimiento y Gestión de Datos
* **Consultas Ultra Rápidas:** Optimizador avanzado de consultas, caché de agregaciones y *TopK Aggregation* (hasta 100 veces más rápido en consultas complejas).
* **Downsampling Automático de Métricas:** Reducción automática de resolución histórica para conservar métricas a largo plazo ocupando mínimo espacio.
* **Pipelines Avanzados y Destinos Remotos:** Transformación mediante funciones VRL y reenvío de datos procesados a sistemas externos.
* **Retención Extendida y Búsqueda Federada:** Gestión flexible de retención de datos y consultas unificadas entre múltiples nodos o clústeres (*Super Cluster*).

### 3. Seguridad, Control de Acceso y Auditoría
* **Control de Acceso Basado en Roles (RBAC):** Creación de roles personalizados y permisos granulares por usuario y stream.
* **Inicio de Sesión Único (SSO):** Integración con proveedores de identidad mediante OIDC, OAuth 2.0, SAML 2.0 y LDAP/AD (Authentik, Keycloak, Google, GitHub, Azure Entra, etc.).
* **Registros de Auditoría Inmutables (*Audit Trail*):** Trazabilidad completa de todas las acciones, cambios y consultas realizadas en el sistema.
* **Enmascaramiento de Datos Sensibles (SDR):** Redacción automática de información privada (IPs, tokens, contraseñas o PII) tanto en la ingesta como en las consultas.
* **Limitación de Tasa (*Rate Limiting*):** Control del flujo de peticiones API para proteger la instancia frente a saturaciones.

## Configuración del Add-on

Antes de iniciar el complemento por primera vez, ve a la pestaña **Configuración** y establece tus credenciales de administrador:

| Opción | Descripción | Valor por defecto |
| :--- | :--- | :--- |
| `root_email` | Correo electrónico del usuario administrador principal | `""` *(Obligatorio)* |
| `root_password` | Contraseña de acceso a la interfaz web | `""` *(Obligatorio)* |
| `retention_days` | Días de retención local de logs y métricas | `30` |
| `log_level` | Nivel de detalle de los registros internos (`info`, `warn`, `error`, `debug`) | `info` |
| `telemetry` | Envío de telemetría anónima de uso a OpenObserve | `false` |
| `env_vars` | Lista opcional de variables de entorno adicionales (`ZO_*`) | `[]` |

---

## Puertos y Acceso

* **Interfaz Web y API HTTP (Ingesta JSON / OTLP / Prometheus):** `5080/tcp`
  * Acceso web: `http://IP_HOME_ASSISTANT:5080/web/`
* **Ingesta gRPC (OpenTelemetry):** `5081/tcp`

---

## Arquitecturas Soportadas

Este complemento soporta compilación nativa para:
* **`amd64`** (Mini PCs Intel/AMD, máquinas virtuales x86_64)
* **`aarch64`** (Raspberry Pi 4/5, Home Assistant Green/Yellow, ODROID)

---

## Aviso de Licencia

El código de empaquetado de este complemento para Home Assistant se distribuye bajo licencia **MIT**. El binario subyacente de **OpenObserve Enterprise** es propiedad de OpenObserve Inc. y se rige por su *End User License Agreement (EULA)*, permitiendo su uso gratuito en entornos autoalojados hasta **50 GB de ingesta diaria**
---


## 3. Complemento de Home Assistant: OpenTelemetry Collector


<p align="center">
  <img src="https://raw.githubusercontent.com/DIAZGZA/Syslog-ASUS---OpenObserve/main/otelcol/logo.png" alt="Logo" width="400">
</p>




Una distribución personalizada de [OpenTelemetry Collector](https://opentelemetry.io) que incluye receptores nativos para **MQTT**, **SNMP (v2c)** y **OTLP**, diseñada para enviar métricas, logs y trazas hacia **OpenObserve Enterprise** u otros destinos. La configuración se gestiona íntegramente desde las opciones del complemento en Home Assistant; los cambios surten efecto tras pulsar **Guardar** y **Reiniciar**.



## Cómo funciona la configuración

Al arrancar, el complemento transforma tus opciones de la interfaz gráfica en archivos de configuración YAML y los fusiona en cuatro capas ordenadas (la última tiene prioridad sobre las anteriores):

1. `selfmonitoring.yaml` — Pipeline interno estático para autocomprobación (*health check*).
2. `otelcol-generated.yaml` — Configuración generada automáticamente a partir de tus opciones de **MQTT** y **Exportadores**.
3. `otelcol-snmp.yaml` — Configuración opcional generada desde el panel visual de **SNMP** (si está activado).
4. `otelcol-override.yaml` — Tu bloque opcional de **Configuración avanzada (`extra_config`)**, que se fusiona al final y sobrescribe o amplía cualquier ajuste previo.

> **Nota:** Los cambios se aplican al reiniciar el complemento (no hay recarga en caliente). Edita las opciones, pulsa **Guardar** y luego **Reiniciar**.

### 3.1 `snmp` (Receptor SNMP para Routers / Switches)

Consulta periódicamente métricas de red mediante **SNMP v2c** y las envía automáticamente al primer exportador configurado (por ejemplo, `otlphttp/0` hacia OpenObserve).

| Clave | Tipo | Por defecto | Descripción |
| :--- | :--- | :--- | :--- |
| `enabled` | bool | `false` | Activa o desactiva las consultas SNMP periódicas. |
| `host` | string | `"192.168.1.1"` | Dirección IP del router ASUS, switch o dispositivo SNMP. |
| `port` | int | `161` | Puerto UDP del agente SNMP en el equipo destino. |
| `community` | password | `"public"` | Cadena de comunidad de lectura SNMP v2c. |
| `interval` | string | `"30s"` | Intervalo entre consultas (ej. `15s`, `30s`, `1m`). |

#### Métricas recopiladas automáticamente por SNMP:
Cuando activas `snmp.enabled: true`, el colector extrae y etiqueta por interfaz (`interface_name`) las siguientes métricas:
* `asus.system.uptime` — Tiempo encendido del dispositivo (en centésimas de segundo).
* `asus.interface.rx.bytes` — Tráfico acumulado de entrada (Bytes recibidos por puerto/interfaz).
* `asus.interface.tx.bytes` — Tráfico acumulado de salida (Bytes enviados por puerto/interfaz).
* `asus.interface.status` — Estado operativo de cada interfaz (`1 = Up`, `2 = Down`).

*(Si deseas añadir OIDs adicionales como CPU, RAM o temperatura, puedes ampliarlos usando el campo `extra_config`).*


## Características y limitaciones técnicas

* **Compilación local:** Al instalar o actualizar este complemento, Home Assistant compila localmente el binario `otelcol` en Go incluyendo los componentes oficiales y el receptor MQTT personalizado. La primera instalación puede tardar varios minutos.
* **Aplicación tras reinicio:** Cualquier cambio en las opciones requiere guardar y reiniciar el complemento.
* **Arquitecturas soportadas:** `amd64` (x86_64) y `aarch64` (ARM64 / Raspberry Pi).

* 

<p align="center">
  <img src="https://raw.githubusercontent.com/DIAZGZA/Syslog-ASUS---OpenObserve/main/syslog_openobserve/logo.png" alt="Logo" width="400">
</p>


## 4. Complemento: Syslog ASUS -> OpenObserve

Puente basado en Fluent Bit que escucha directamente en la red del host (`host_network: true`) para evitar problemas de redirección UDP en Docker y facilita toda la configuración desde la pestaña gráfica del add-on.

* **Parser integrado:** Extrae automáticamente prioridad, fecha, proceso del router (`wlceventd`, `dnsmasq`, `kernel`), PID y mensaje.
* **Parámetros configurables:**
  * `parser`: Nombre del parser en `parsers.conf` (por defecto `asus-syslog`).
  * `port` y `mode`: Puerto y protocolo de escucha (por defecto `5140` y `udp`).
  * `openobserve_host` y `openobserve_port`: Dirección IP y puerto de OpenObserve (`5080`).
  * `nombre_stream`: Nombre de la tabla (*Stream*) destino dentro de la organización `default`.
  * `http_user` y `http_passwd`: Correo electrónico y contraseña del usuario de OpenObserve.
* **Ajuste en el router ASUS:** En **Registro del sistema -> Configuración general**, apunta el servidor remoto a la IP de Home Assistant, puerto `5140` y establece el filtro de urgencia en `info` o `notice`.
* **Guía avanzada (SQL y VRL):** Consulta la [documentación de Syslog ASUS](syslog_openobserve/DOCS.md).

---

## Créditos y agradecimientos

Este repositorio integra y adapta proyectos de la comunidad de código abierto:

* **Complemento base de OpenObserve:** Basado en el trabajo original de **Sm0by** ([Sm0by/ha-addon-openobserve](https://github.com/Sm0by/ha-addon-openobserve)).
* **Base de Fluent Bit para Home Assistant:** Inspirado en el complemento de **ablyler** ([ablyler/ha-addon-fluent-bit](https://github.com/ablyler/ha-addon-fluent-bit)), adaptado y ampliado con `host_network: true`, parser personalizado para routers ASUS y configuración dinámica de *Streams* desde la interfaz.

---

## Soporte y Licencia

* **Incidencias y mejoras:** [GitHub Issues](https://github.com).
* **Licencia:** Los archivos de configuración de este repositorio se distribuyen bajo licencia MIT. El binario incluido de OpenObserve está sujeto a la licencia GNU AGPL v3.
