<p align="center">
  <img src="https://raw.githubusercontent.com/DIAZGZA/Syslog-ASUS---OpenObserve/main/openobserve/icon.png" alt="Icono de OpenObserve" width="96">
</p>
<p align="center">
  <img src="https://raw.githubusercontent.com/DIAZGZA/Syslog-ASUS---OpenObserve/main/openobserve/logo.png" alt="Logo de OpenObserve" width="320">
</p>

<p align="center">
  <img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2FDIAZGZA%2FSyslog-ASUS---OpenObserve%2Fmain%2Fopenobserve%2Fconfig.yaml&query=%24.version&label=versi%C3%B3n&color=41BDF5" alt="Versión">
  <img src="https://img.shields.io/badge/amd64-s%C3%AD-success" alt="amd64">
  <img src="https://img.shields.io/badge/aarch64-s%C3%AD-success" alt="aarch64">
</p>

# 🔭 OpenObserve

Guarda, busca y dibuja logs, métricas y trazas. Funciona en modo de un solo nodo y conserva todo en `/data/openobserve`.

---

## 🚀 Instalación

<p align="center">
  <a href="https://my.home-assistant.io/redirect/supervisor_addon/?addon=3731c70d_openobserve-community&repository_url=https%3A%2F%2Fgithub.com%2FDIAZGZA%2FSyslog-ASUS---OpenObserve"><img src="https://my.home-assistant.io/badges/supervisor_addon.svg" alt="Instalar OpenObserve en Home Assistant" width="230"></a>
</p>

1. 🖱️ Pulsa el botón. Se abre **OpenObserve** en tu Home Assistant y, si falta el repositorio, te propone añadirlo.
2. ⬇️ Pulsa **Instalar**.
3. ⚙️ Rellena la pestaña **Configuración** y pulsa **Guardar**.
4. ▶️ En **Información**, pulsa **Iniciar**.
5. 🌐 Entra en `http://IP_DE_HOME_ASSISTANT:5080/web/`.

<details>
<summary>🔧 ¿El botón no funciona? Instalación manual</summary>

1. Ve a **Ajustes → Aplicaciones → Instalar aplicación**. En versiones antiguas: **Ajustes → Complementos → Tienda de complementos**.
2. Abre **⋮ → Repositorios** y añade:

```text
https://github.com/DIAZGZA/Syslog-ASUS---OpenObserve
```

3. Busca **OpenObserve** en la tienda e instálala.

</details>

---

## ⚙️ Configuración

| Opción | Por defecto | Descripción |
| :--- | :--- | :--- |
| `root_email` | — | 📧 Correo del administrador. **Obligatorio.** |
| `root_password` | — | 🔑 Contraseña del administrador. **Obligatoria.** |
| `retention_days` | `30` | 🗓️ Días que se guardan los datos (de 3 a 3650). |
| `log_level` | `info` | 📋 `error`, `warn`, `info`, `debug` o `trace`. |
| `telemetry` | `false` | 📤 Enviar datos de uso anónimos a OpenObserve. |
| `web_url` | — | 🔗 Dirección de la web, para los enlaces de las alertas. |
| `env_vars` | `[]` | 🧪 Otras variables `ZO_*`. Consulta la [lista completa](https://openobserve.ai/docs/administration/configuration/environment-variables/). |

> [!IMPORTANT]
> La contraseña necesita **de 8 a 128 caracteres**, con al menos una minúscula, una mayúscula, un número y un símbolo. Si no los tiene, OpenObserve no arranca.

> [!NOTE]
> `root_email` y `root_password` solo se usan en el **primer arranque**, para crear el administrador. Después, cambia la contraseña desde la web de OpenObserve.

---

## 📥 Enviar datos a OpenObserve

| Protocolo | Dirección |
| :--- | :--- |
| 🌐 OTLP/HTTP | `http://IP_DE_HOME_ASSISTANT:5080/api/default` |
| ⚡ OTLP/gRPC | `IP_DE_HOME_ASSISTANT:5081` |

`default` es la organización. En OTLP/HTTP, el programa que envía añade `/v1/logs`, `/v1/metrics` o `/v1/traces`.

### 🔑 Autenticación

1. En la web de OpenObserve, abre **Data sources → Custom → OpenTelemetry (OTLP)**.
2. Copia la cabecera con el **botón Copiar**. Si la seleccionas a mano, copiarás los puntos que ocultan el token.

```text
Authorization: Basic TU_TOKEN
```

En gRPC, añade también la cabecera `organization: default`.

### 🤝 Aplicaciones de este repositorio

- 📝 [**Syslog ASUS**](https://github.com/DIAZGZA/Syslog-ASUS---OpenObserve/blob/main/syslog_openobserve/DOCS.md) envía los logs del router.
- 📡 [**OpenTelemetry Collector**](https://github.com/DIAZGZA/Syslog-ASUS---OpenObserve/blob/main/otelcol/DOCS.md) envía métricas por SNMP y mensajes MQTT.

Para los logs y eventos de Home Assistant puedes usar la integración [Remote Logger](https://remote-logger.rhizomatics.org.uk), disponible en HACS.

---

## 🔔 Alertas hacia equipos de tu red

OpenObserve bloquea por seguridad los envíos a direcciones privadas. Para mandar una alerta a un equipo de tu red, por ejemplo a un webhook de Home Assistant, permite su IP:

```yaml
env_vars:
  - name: ZO_SSRF_ALLOWED_CIDRS
    value: "192.168.1.10/32"
```

Separa varias direcciones con comas. Para permitir nombres de equipo, usa `ZO_SSRF_ALLOWED_HOSTS`. Reinicia la aplicación después del cambio.

---

## 💾 Copias de seguridad y memoria

- 🧊 Home Assistant **detiene** OpenObserve durante la copia, para que los datos queden consistentes.
- 📦 Cuantos más datos guardes, más ocupará la copia. Si crece demasiado, baja `retention_days`.
- 🧠 En equipos con poca memoria, limita su uso con `ZO_MEM_TABLE_MAX_SIZE` en `env_vars`.

---

## 🔌 Puertos

| Puerto | Uso |
| :--- | :--- |
| `5080/tcp` | 🌐 Web, API y OTLP/HTTP |
| `5081/tcp` | ⚡ OTLP/gRPC |

---

## 🩺 Solución de problemas

| Problema | Qué hacer |
| :--- | :--- |
| ❌ No arranca | Mira la pestaña **Registro**. Lo habitual es que falten el correo o la contraseña, o que esta sea débil. |
| 🔁 El puerto está ocupado | No ejecutes a la vez OpenObserve y OpenObserve Enterprise. |
| 🚫 `401 Unauthorized` | Copia de nuevo el token con el **botón Copiar**. Debe empezar por `Basic `. |
| 📉 No ves las métricas | Búscalas en **Metrics** o en **Streams → Metrics**, no en **Logs**. |
| 🔄 Se para solo | Activa **Watchdog** en la pestaña **Información**. |

---

## 📄 Licencia

Incluye el binario oficial de OpenObserve sin modificar, con licencia [AGPL v3](https://github.com/openobserve/openobserve/blob/main/LICENSE). El texto y el enlace al código fuente están en `/usr/share/doc/openobserve/`. Los archivos de la aplicación usan licencia MIT.

Es un proyecto de la comunidad, sin relación con OpenObserve Inc. ni con el proyecto Home Assistant.

## 🆘 Ayuda

¿Has encontrado un fallo? Abre una [incidencia en GitHub](https://github.com/DIAZGZA/Syslog-ASUS---OpenObserve/issues). Antes de pegar un registro o una configuración, **borra contraseñas, tokens y comunidades SNMP**.
