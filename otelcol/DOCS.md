<p align="center">
  <img src="https://raw.githubusercontent.com/DIAZGZA/Syslog-ASUS---OpenObserve/main/otelcol/icon.png" alt="Icono de OpenTelemetry Collector" width="96">
</p>
<p align="center">
  <img src="https://raw.githubusercontent.com/DIAZGZA/Syslog-ASUS---OpenObserve/main/otelcol/logo.png" alt="Logo de OpenTelemetry Collector" width="126">
</p>

<p align="center">
  <img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2FDIAZGZA%2FSyslog-ASUS---OpenObserve%2Fmain%2Fotelcol%2Fconfig.yaml&query=%24.version&label=versi%C3%B3n&color=41BDF5" alt="Versión">
  <img src="https://img.shields.io/badge/amd64-s%C3%AD-success" alt="amd64">
  <img src="https://img.shields.io/badge/aarch64-s%C3%AD-success" alt="aarch64">
</p>

# 📡 OpenTelemetry Collector

Recoge datos por **SNMP**, **MQTT** y **OTLP**, y los envía a **OpenObserve** u otros destinos.

---

## 🚀 Instalación

<p align="center">
  <a href="https://my.home-assistant.io/redirect/supervisor_addon/?addon=3731c70d_otelcol&repository_url=https%3A%2F%2Fgithub.com%2FDIAZGZA%2FSyslog-ASUS---OpenObserve"><img src="https://my.home-assistant.io/badges/supervisor_addon.svg" alt="Instalar OpenTelemetry Collector en Home Assistant" width="230"></a>
</p>

1. 🖱️ Pulsa el botón. Se abre **OpenTelemetry Collector** en tu Home Assistant y, si falta el repositorio, te propone añadirlo.
2. ⬇️ Pulsa **Instalar**. 🕐 La primera vez tarda varios minutos, porque se compila en tu equipo.
3. ⚙️ Rellena la pestaña **Configuración** y pulsa **Guardar**.
4. ▶️ En **Información**, pulsa **Iniciar**.

<details>
<summary>🔧 ¿El botón no funciona? Instalación manual</summary>

1. Ve a **Ajustes → Aplicaciones → Instalar aplicación**. En versiones antiguas: **Ajustes → Complementos → Tienda de complementos**.
2. Abre **⋮ → Repositorios** y añade:

```text
https://github.com/DIAZGZA/Syslog-ASUS---OpenObserve
```

3. Busca **OpenTelemetry Collector** en la tienda e instálala.

</details>

> [!NOTE]
> Los cambios se aplican al pulsar **Guardar** y **Reiniciar**.

---

## 🔭 Conectar con OpenObserve

1. En OpenObserve, abre **Data sources → Custom → OpenTelemetry (OTLP)**.
2. Copia la cabecera `Authorization` con el **botón Copiar**.
3. En esta aplicación, abre **Configuración → ⋮ → Editar en YAML** y añade:

```yaml
exporters:
  - type: otlphttp
    endpoint: http://IP_DE_HOME_ASSISTANT:5080/api/default
    headers:
      - Authorization=Basic TU_TOKEN
```

> [!WARNING]
> Entre `Authorization` y `Basic` va un **signo igual**, no dos puntos. Si el token sale como `••••`, no lo has copiado con el botón.

Las métricas aparecen en OpenObserve en **Metrics** y en **Streams → Metrics**.

---

## 🔌 Equipos SNMP (`snmp_devices`)

Consulta uno o varios equipos por **SNMP v2c**. Deja la lista vacía para desactivarlo.

```yaml
snmp_devices:
  - name: router-asus
    host: 192.168.1.1
    community: TU_COMUNIDAD
    profile: asus
  - name: switch-tplink
    host: 192.168.1.2
    community: TU_COMUNIDAD
    profile: tplink_poe
```

| Clave | Por defecto | Descripción |
| :--- | :--- | :--- |
| `name` | — | 🏷️ Nombre del equipo. Sale en cada métrica como `device`. |
| `host` | — | 🌐 IP del router o switch. |
| `port` | `161` | 🚪 Puerto UDP. |
| `community` | `public` | 🔑 Comunidad de **solo lectura**. |
| `interval` | `30s` | ⏱️ Tiempo entre consultas, como `30s` o `1m`. |
| `profile` | `asus` | 🧩 `asus` o `tplink_poe`. |

> [!IMPORTANT]
> Activa antes SNMP en cada equipo. No todos los routers ASUS lo incluyen.

### 📈 Métricas de los dos perfiles

| Métrica | Qué mide |
| :--- | :--- |
| `snmp.system.uptime` | ⏳ Tiempo encendido, en centésimas de segundo |
| `snmp.interface.rx.bytes` · `snmp.interface.tx.bytes` | 🔄 Tráfico acumulado |
| `snmp.interface.rx.errors` · `snmp.interface.tx.errors` | ⚠️ Errores acumulados |
| `snmp.interface.status` | 🟢 `1` conectado · 🔴 `2` desconectado |
| `snmp.interface.speed` | 🚀 Velocidad del enlace, en Mbit/s |

Las de interfaz llevan el atributo `interface_name`.

### ⚡ Métricas PoE (`tplink_poe`)

Para switches TP-Link JetStream con PoE, como el T1500G-10MPS.

| Métrica | Qué mide |
| :--- | :--- |
| `snmp.poe.consumption` · `snmp.poe.remaining` | 🔋 Potencia total usada y disponible, en **décimas de vatio** |
| `snmp.poe.port.power` | ⚡ Potencia por puerto, en **décimas de vatio** |
| `snmp.poe.port.current` | 🔌 Corriente por puerto, en mA |
| `snmp.poe.port.voltage` | 🔋 Voltaje por puerto, en **décimas de voltio** |
| `snmp.poe.port.status` | 🚦 Estado del puerto |

Divide entre 10 los valores en décimas. Las de puerto llevan el atributo `poe_port`.

<details>
<summary>🚦 Valores de <code>snmp.poe.port.status</code></summary>

| Valor | Estado |
| :---: | :--- |
| `0` | Apagado |
| `1` | Encendiendo |
| `2` | Encendido |
| `3` | Sobrecarga |
| `4` | Cortocircuito |
| `5` | Dispositivo no estándar |
| `6` | Voltaje alto |
| `7` | Voltaje bajo |
| `8` | Fallo de hardware |
| `9` | Exceso de temperatura |

</details>

---

## 🏠 MQTT (`mqtt`)

```yaml
mqtt:
  broker: core-mosquitto
  username: TU_USUARIO
  password: TU_CONTRASEÑA
  signal: metrics
  topics:
    - zigbee2mqtt/#
```

| Clave | Por defecto | Descripción |
| :--- | :--- | :--- |
| `broker` | — | 🌐 Nombre o IP del broker, sin protocolo ni puerto. Vacío lo desactiva. |
| `port` | `1883` | 🚪 Usa `8883` con TLS. |
| `topics` | `[]` | 🗂️ Temas a escuchar. Admite `+` y `#`. |
| `qos` | `0` | 📶 Calidad de servicio: `0`, `1` o `2`. |
| `username` · `password` | — | 🔑 Credenciales del broker. |
| `client_id` | `otelcol` | 🏷️ Identificador del cliente. |
| `tls` | `false` | 🔒 Conexión cifrada. |
| `signal` | `metrics` | 🔀 `metrics` o `logs`. |

- 📈 **`metrics`:** cada número o booleano se convierte en una métrica. `{"temperature":21.5,"state":"ON"}` genera `temperature=21.5` e ignora `state`.
- 📝 **`logs`:** cada mensaje se guarda completo como un registro.

---

## 📤 Destinos (`exporters`)

| Tipo | Para qué sirve | `endpoint` |
| :--- | :--- | :--- |
| 🌐 `otlphttp` | OpenObserve y otros por HTTP | **Obligatorio** |
| ⚡ `otlp` | Destinos por gRPC | **Obligatorio** |
| 📊 `prometheus` | Publica las métricas para Prometheus | `0.0.0.0:8889` |
| 🗄️ `clickhouse` | Base de datos ClickHouse | **Obligatorio** |
| 📁 `file` | Guarda en un archivo | `/share/otelcol/telemetry.json` |
| 🐞 `debug` | Muestra los datos en el registro | No se usa |

`headers` admite pares `Clave=Valor` en `otlp` y `otlphttp`. ClickHouse usa además `database`, `username`, `password`, `ttl` y `timeout`.

---

## 🧪 Configuración avanzada (`extra_config`)

Añade YAML propio del Collector. Se aplica al final y tiene prioridad sobre las demás opciones.

```yaml
extra_config: |
  processors:
    batch:
      timeout: 10s
```

<details>
<summary>🔀 Usar MQTT como métricas y logs a la vez</summary>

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

Si defines los pipelines a mano, añade también tus equipos SNMP a `receivers` de `metrics`, por ejemplo `snmp/switch-tplink`. El nombre exacto sale en el registro.

</details>

> [!WARNING]
> Si existe el archivo `/share/otelcol/extra_config.yaml`, también se fusiona y puede **cambiar lo que pones en la interfaz**. Si tus equipos o destinos no aparecen, renómbralo a `extra_config.yaml.bak` y reinicia.

---

## 🔌 Puertos

| Puerto | Uso |
| :--- | :--- |
| `4317/tcp` | ⚡ OTLP/gRPC |
| `4318/tcp` | 🌐 OTLP/HTTP |
| `8889/tcp` | 📊 Prometheus, solo con ese destino |
| `13133/tcp` | 🩺 Comprobación de estado |

---

## 🩺 Solución de problemas

| Problema | Qué hacer |
| :--- | :--- |
| 🚫 Error `401` | Copia de nuevo el token con el **botón Copiar** y usa el formato `Authorization=Basic …`. |
| 📭 Un equipo no envía datos | Revisa la IP, que SNMP esté activado y que la comunidad sea idéntica. |
| 📉 No ves las métricas | Búscalas en **Metrics**, no en **Logs**. |
| ❓ `Missing option 'snmp'…` | Estás mezclando opciones de una versión antigua. Usa `snmp_devices`. |

## 🆘 Ayuda

¿Has encontrado un fallo? Abre una [incidencia en GitHub](https://github.com/DIAZGZA/Syslog-ASUS---OpenObserve/issues). Antes de pegar un registro o una configuración, **borra contraseñas, tokens y comunidades SNMP**.
