<p align="center">
  <img src="https://raw.githubusercontent.com/DIAZGZA/Syslog-ASUS---OpenObserve/main/openobserve/logo.png" alt="Logo de OpenObserve" width="250">
  <img src="https://raw.githubusercontent.com/DIAZGZA/Syslog-ASUS---OpenObserve/main/openobserve-enterprise/logo.png" alt="Logo de OpenObserve Enterprise" width="250">
  <img src="https://raw.githubusercontent.com/DIAZGZA/Syslog-ASUS---OpenObserve/main/otelcol/logo.png" alt="Logo de OpenTelemetry Collector" width="110">
  <img src="https://raw.githubusercontent.com/DIAZGZA/Syslog-ASUS---OpenObserve/main/syslog_openobserve/logo.png" alt="Logo de Syslog ASUS -> OpenObserve" width="128">
</p>

<h1 align="center">🏠 Observabilidad para Home Assistant</h1>

<p align="center">
  Métricas y logs de tu router, tu switch y tu casa, en un solo panel y sin salir de tu red.
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Home%20Assistant-aplicaciones-41BDF5?logo=homeassistant&logoColor=white" alt="Home Assistant">
  <img src="https://img.shields.io/badge/amd64-s%C3%AD-success" alt="amd64">
  <img src="https://img.shields.io/badge/aarch64-s%C3%AD-success" alt="aarch64">
</p>

---

## 🚀 Instalación con un clic

<p align="center">
  <a href="https://my.home-assistant.io/redirect/supervisor_add_addon_repository/?repository_url=https%3A%2F%2Fgithub.com%2FDIAZGZA%2FSyslog-ASUS---OpenObserve"><img src="https://my.home-assistant.io/badges/supervisor_add_addon_repository.svg" alt="Añadir el repositorio a Home Assistant" width="320"></a>
</p>

El botón añade este repositorio a tu Home Assistant. Después, instala las aplicaciones que necesites:

| | 📦 Aplicación | 🖱️ Instalar |
| :---: | :--- | :---: |
| <img src="https://raw.githubusercontent.com/DIAZGZA/Syslog-ASUS---OpenObserve/main/openobserve/icon.png" alt="Icono de OpenObserve" width="64"> | **[OpenObserve](openobserve/README.md)**<br>🔭 Guarda y consulta logs, métricas y trazas.<br>[📖 Documentación](openobserve/DOCS.md) | <a href="https://my.home-assistant.io/redirect/supervisor_addon/?addon=3731c70d_openobserve-community&repository_url=https%3A%2F%2Fgithub.com%2FDIAZGZA%2FSyslog-ASUS---OpenObserve"><img src="https://my.home-assistant.io/badges/supervisor_addon.svg" alt="Instalar OpenObserve en Home Assistant" width="190"></a> |
| <img src="https://raw.githubusercontent.com/DIAZGZA/Syslog-ASUS---OpenObserve/main/openobserve-enterprise/icon.png" alt="Icono de OpenObserve Enterprise" width="64"> | **[OpenObserve Enterprise](openobserve-enterprise/README.md)**<br>🏢 Lo mismo, con las funciones de la edición Enterprise.<br>[📖 Documentación](openobserve-enterprise/DOCS.md) | <a href="https://my.home-assistant.io/redirect/supervisor_addon/?addon=3731c70d_openobserve-enterprise&repository_url=https%3A%2F%2Fgithub.com%2FDIAZGZA%2FSyslog-ASUS---OpenObserve"><img src="https://my.home-assistant.io/badges/supervisor_addon.svg" alt="Instalar OpenObserve Enterprise en Home Assistant" width="190"></a> |
| <img src="https://raw.githubusercontent.com/DIAZGZA/Syslog-ASUS---OpenObserve/main/otelcol/icon.png" alt="Icono de OpenTelemetry Collector" width="64"> | **[OpenTelemetry Collector](otelcol/README.md)**<br>📡 Lee equipos por **SNMP**, escucha **MQTT** y recibe **OTLP**.<br>[📖 Documentación](otelcol/DOCS.md) | <a href="https://my.home-assistant.io/redirect/supervisor_addon/?addon=3731c70d_otelcol&repository_url=https%3A%2F%2Fgithub.com%2FDIAZGZA%2FSyslog-ASUS---OpenObserve"><img src="https://my.home-assistant.io/badges/supervisor_addon.svg" alt="Instalar OpenTelemetry Collector en Home Assistant" width="190"></a> |
| <img src="https://raw.githubusercontent.com/DIAZGZA/Syslog-ASUS---OpenObserve/main/syslog_openobserve/icon.png" alt="Icono de Syslog ASUS -> OpenObserve" width="64"> | **[Syslog ASUS -> OpenObserve](syslog_openobserve/README.md)**<br>📝 Recibe los **logs** de routers ASUS.<br>[📖 Documentación](syslog_openobserve/DOCS.md) | <a href="https://my.home-assistant.io/redirect/supervisor_addon/?addon=3731c70d_syslog_openobserve&repository_url=https%3A%2F%2Fgithub.com%2FDIAZGZA%2FSyslog-ASUS---OpenObserve"><img src="https://my.home-assistant.io/badges/supervisor_addon.svg" alt="Instalar Syslog ASUS -> OpenObserve en Home Assistant" width="190"></a> |

> [!NOTE]
> Los botones usan [My Home Assistant](https://my.home-assistant.io). Abren la aplicación en tu sistema y solo tienes que confirmar y pulsar **Instalar**. Necesitas **Home Assistant OS** o **Supervised**.

<details>
<summary>🔧 Instalación manual</summary>

1. Ve a **Ajustes → Aplicaciones → Instalar aplicación**. En versiones antiguas: **Ajustes → Complementos → Tienda de complementos**.
2. Abre **⋮ → Repositorios** y añade:

```text
https://github.com/DIAZGZA/Syslog-ASUS---OpenObserve
```

3. Cierra la ventana y busca las aplicaciones en la tienda.

</details>

---

## 🧩 Cómo encaja todo

```mermaid
flowchart LR
    R["📶 Router ASUS"] -- "Syslog · UDP 5140" --> S["📝 Syslog ASUS"]
    R -- "SNMP · UDP 161" --> C["📡 OpenTelemetry Collector"]
    W["🔌 Switch TP-Link PoE"] -- "SNMP · UDP 161" --> C
    M["🏠 Broker MQTT"] --> C
    S -- "Logs" --> O["🔭 OpenObserve"]
    C -- "Métricas y logs" --> O
```

| Quiero… | Instala |
| :--- | :--- |
| 📝 Ver los **logs** del router ASUS | OpenObserve + Syslog ASUS |
| 📈 Ver **tráfico, puertos y PoE** de router y switch | OpenObserve + OpenTelemetry Collector |
| 🏠 Guardar mensajes **MQTT** | OpenObserve + OpenTelemetry Collector |

> [!IMPORTANT]
> Instala **una sola edición** de OpenObserve: la normal o la Enterprise. Las dos usan los puertos `5080` y `5081`.

---

## ⚡ Puesta en marcha

1. 🔭 **OpenObserve:** pon un correo y una contraseña, inícialo y entra en `http://IP_DE_HOME_ASSISTANT:5080/web/`.
2. 📝 **Syslog ASUS:** indica la IP de OpenObserve y tus credenciales. Después, apunta el syslog del router a Home Assistant, puerto `5140`.
3. 📡 **OpenTelemetry Collector:** añade tus equipos en `snmp_devices` y OpenObserve en `exporters`.
4. 📊 En OpenObserve, mira los logs en **Logs** y las métricas en **Metrics**.

---

## 🔌 Puertos

| Puerto | Aplicación | Uso |
| :--- | :--- | :--- |
| `5080/tcp` | 🔭 OpenObserve | Web, API y OTLP/HTTP |
| `5081/tcp` | 🔭 OpenObserve | OTLP/gRPC |
| `5140/udp` | 📝 Syslog ASUS | Recepción de syslog (configurable) |
| `4317/tcp` | 📡 Collector | OTLP/gRPC |
| `4318/tcp` | 📡 Collector | OTLP/HTTP |
| `8889/tcp` | 📡 Collector | Métricas Prometheus (opcional) |
| `13133/tcp` | 📡 Collector | Comprobación de estado |

---

## 🔒 Seguridad

- 🚫 No abras estos puertos hacia Internet: el tráfico va **sin cifrar**.
- 🔑 Usa una comunidad SNMP de **solo lectura** y distinta de `public`.
- 🙈 No subas a GitHub contraseñas, tokens ni comunidades.

---

## 🙏 Créditos

- 🔭 **OpenObserve:** basado en [Sm0by/ha-addon-openobserve](https://github.com/Sm0by/ha-addon-openobserve).
- 📝 **Syslog ASUS:** inspirado en [ablyler/ha-addon-fluent-bit](https://github.com/ablyler/ha-addon-fluent-bit).
- 📡 **OpenTelemetry Collector:** basado en [jordan-simonovski/ha-otelcol](https://github.com/jordan-simonovski/ha-otelcol).

## 📄 Licencia

Los archivos de configuración de este repositorio se distribuyen bajo licencia **MIT**, salvo **OpenTelemetry Collector**, que usa **Apache-2.0**. OpenObserve se rige por **AGPL v3** y OpenObserve Enterprise por su propia **EULA**.

Es un proyecto de la comunidad, sin relación con OpenObserve Inc., ASUS, TP-Link ni el proyecto Home Assistant.

## 🆘 Ayuda

¿Has encontrado un fallo? Abre una [incidencia en GitHub](https://github.com/DIAZGZA/Syslog-ASUS---OpenObserve/issues). Antes de pegar un registro o una configuración, **borra contraseñas, tokens y comunidades SNMP**.
