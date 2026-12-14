<p align="center">
  <img src="icon.png" alt="Logo" width="400">
</p>

# Complemento de Home Assistant: OpenTelemetry Collector

Una distribución personalizada de [OpenTelemetry Collector](https://opentelemetry.io) que incluye receptores nativos para **MQTT**, **SNMP (v2c)** y **OTLP**, diseñada para enviar métricas, logs y trazas hacia **OpenObserve Enterprise** u otros destinos. La configuración se gestiona íntegramente desde las opciones del complemento en Home Assistant; los cambios surten efecto tras pulsar **Guardar** y **Reiniciar**.

---

## Cómo funciona la configuración

Al arrancar, el complemento transforma tus opciones de la interfaz gráfica en archivos de configuración YAML y los fusiona en cuatro capas ordenadas (la última tiene prioridad sobre las anteriores):

1. `selfmonitoring.yaml` — Pipeline interno estático para autocomprobación (*health check*).
2. `otelcol-generated.yaml` — Configuración generada automáticamente a partir de tus opciones de **MQTT** y **Exportadores**.
3. `otelcol-snmp.yaml` — Configuración opcional generada desde el panel visual de **SNMP** (si está activado).
4. `otelcol-override.yaml` — Tu bloque opcional de **Configuración avanzada (`extra_config`)**, que se fusiona al final y sobrescribe o amplía cualquier ajuste previo.

> **Nota:** Los cambios se aplican al reiniciar el complemento (no hay recarga en caliente). Edita las opciones, pulsa **Guardar** y luego **Reiniciar**.

---

## Opciones de Configuración

### 1. `mqtt` (Receptor MQTT)

Habilita la ingesta de mensajes desde un broker MQTT. Deja el campo `broker` vacío para desactivarlo.

| Clave | Tipo | Por defecto | Descripción |
| :--- | :--- | :--- | :--- |
| `broker` | string | `""` | IP o nombre de host del broker (sin protocolo ni puerto). Vacío lo desactiva. |
| `port` | int | `1883` | Puerto del broker (usa `8883` si utilizas TLS). |
| `topics` | list(string) | `[]` | Lista de temas (*topics*) a los que suscribirse (admite comodines `+` y `#`). |
| `qos` | int (0-2) | `0` | Nivel de calidad de servicio (QoS) MQTT. |
| `username` | string | - | Usuario opcional del broker. |
| `password` | password | - | Contraseña opcional del broker. |
| `client_id` | string | `otelcol-ha` | Identificador de cliente MQTT. |
| `tls` | bool | `false` | Conectar mediante TLS cifrado (`ssl://`). |
| `signal` | metrics \| logs | `metrics` | Tipo de señal en la que se convertirán los mensajes recibidos. |

Para consumir el bus MQTT de Home Assistant, apunta `broker` a `core-mosquitto` y suscríbete a temas como `homeassistant/#` o `zigbee2mqtt/#`.

#### Modo `signal: metrics` (por defecto)
Cada mensaje se convierte en uno o varios puntos de datos tipo **Gauge**, añadiendo el tema original en el atributo `mqtt.topic`:
* **Objeto JSON:** Cada campo numérico o booleano se convierte en una métrica con su nombre (los objetos anidados se aplanan con puntos). Ejemplo: `{"temperature":21.5,"humidity":60,"state":"ON"}` genera `temperature=21.5` y `humidity=60` (ignora `state`).
* **Número simple** (ej. `21.5`): Genera una métrica nombrada según el tema (ej. `home/salon/temp` → `home.salon.temp`).
* **Booleano:** Se convierte en `1` o `0`.

#### Modo `signal: logs`
Cada mensaje se guarda como **un registro de log completo**: el contenido es el cuerpo del log, incluyendo `mqtt.topic`, `mqtt.qos`, `mqtt.retained` y `mqtt.message_id` como atributos.

---

### 2. `snmp` (Receptor SNMP para Routers / Switches)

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

---

### 3. `exporters` (Destinos de Telemetría)

Lista de destinos donde se enviarán los datos recopilados.

| Campo | Tipo | Descripción |
| :--- | :--- | :--- |
| `type` | otlp \| otlphttp \| prometheus \| file \| debug | Tipo de exportador. |
| `endpoint` | string | URL de destino (OTLP/OTLP-HTTP), dirección de escucha Prometheus o ruta de archivo. |
| `headers` | list(string) | Pares `Clave=Valor` para autenticación (solo OTLP / OTLP-HTTP). |

#### Ejemplo de configuración hacia OpenObserve Enterprise (local en HAOS):
1. Obtén tu cabecera `Authorization` en **OpenObserve > Data sources > Custom > OpenTelemetry (OTLP)**.
2. Configura `exporters` en la pestaña **Configuración** (en modo YAML) de este complemento:

```yaml
exporters:
  - type: otlphttp
    endpoint: "http://local-openobserve:5080/api/default"
    headers:
      - "Authorization=Basic TU_TOKEN_BASE64_DE_OPENOBSERVE"
      - "stream-name=default"
```

---

### 4. `extra_config` (Configuración avanzada YAML)

Bloque YAML opcional de OpenTelemetry Collector que se aplica en último lugar. Úsalo para definir procesadores personalizados, nuevos OIDs SNMP, receptores adicionales o pipelines divididos.

```yaml
extra_config: |
  processors:
    batch:
      timeout: 10s
```

---

## Usar MQTT simultáneamente como métricas y logs

La opción `mqtt.signal` conecta el receptor MQTT a un único pipeline. Si deseas procesar los mismos mensajes MQTT como métricas y como registros de log al mismo tiempo, utiliza `extra_config`:

```yaml
extra_config: |
  receivers:
    mqtt:
      broker: core-mosquitto
      topics: ["zigbee2mqtt/#"]
  service:
    pipelines:
      metrics:
        receivers: [otlp, mqtt]
        exporters: [otlphttp/0]
      logs:
        receivers: [otlp, mqtt]
        exporters: [otlphttp/0]
```

*(Nota: Al definir `service.pipelines` manualmente en `extra_config`, asegúrate de incluir también el pipeline `metrics/snmp` si tienes activado el receptor visual SNMP).*

---

## Puertos expuestos

| Puerto | Función |
| :--- | :--- |
| `4317/tcp` | Receptor OTLP gRPC |
| `4318/tcp` | Receptor OTLP HTTP |
| `8889/tcp` | Exportador de métricas Prometheus (solo activo si se configura un exportador `prometheus`) |

---

## Características y limitaciones técnicas

* **Compilación local:** Al instalar o actualizar este complemento, Home Assistant compila localmente el binario `otelcol` en Go incluyendo los componentes oficiales y el receptor MQTT personalizado. La primera instalación puede tardar varios minutos.
* **Aplicación tras reinicio:** Cualquier cambio en las opciones requiere guardar y reiniciar el complemento.
* **Arquitecturas soportadas:** `amd64` (x86_64) y `aarch64` (ARM64 / Raspberry Pi).
