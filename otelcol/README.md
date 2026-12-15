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

# 📡 OpenTelemetry Collector para Home Assistant

Recoge datos de tu **router**, tu **switch** y tu broker **MQTT**, y los envía a **OpenObserve** u otros destinos.

## ✨ Qué ofrece

- 🔌 **SNMP v2c** con perfiles ya preparados para routers ASUS y switches TP-Link con PoE
- 🧩 **Varios equipos** a la vez, cada uno con su nombre
- 🏠 **MQTT** convertido en métricas o en logs
- 📥 **OTLP** por gRPC (`4317`) y HTTP (`4318`)
- 📤 Salida hacia OpenObserve, Prometheus, ClickHouse o un archivo
- 🖱️ Todo se configura desde la interfaz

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

---

## ⚡ Ejemplo rápido

Router y switch hacia OpenObserve. En **Configuración → ⋮ → Editar en YAML**:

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
exporters:
  - type: otlphttp
    endpoint: http://IP_DE_HOME_ASSISTANT:5080/api/default
    headers:
      - Authorization=Basic TU_TOKEN
```

---

## 📖 Documentación completa

Está en la pestaña **Documentación** de la aplicación y en [DOCS.md](https://github.com/DIAZGZA/Syslog-ASUS---OpenObserve/blob/main/otelcol/DOCS.md).

## 📄 Créditos y licencia

Basado en [jordan-simonovski/ha-otelcol](https://github.com/jordan-simonovski/ha-otelcol). Licencia **Apache-2.0**.
