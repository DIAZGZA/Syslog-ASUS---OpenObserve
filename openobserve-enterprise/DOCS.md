<p align="center">
  <img src="https://raw.githubusercontent.com/DIAZGZA/Syslog-ASUS---OpenObserve/main/openobserve-enterprise/icon.png" alt="Icono de OpenObserve Enterprise" width="96">
</p>
<p align="center">
  <img src="https://raw.githubusercontent.com/DIAZGZA/Syslog-ASUS---OpenObserve/main/openobserve-enterprise/logo.png" alt="Logo de OpenObserve Enterprise" width="420">
</p>

<p align="center">
  <img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2FDIAZGZA%2FSyslog-ASUS---OpenObserve%2Fmain%2Fopenobserve-enterprise%2Fconfig.yaml&query=%24.version&label=versi%C3%B3n&color=41BDF5" alt="Versión">
  <img src="https://img.shields.io/badge/amd64-s%C3%AD-success" alt="amd64">
  <img src="https://img.shields.io/badge/aarch64-s%C3%AD-success" alt="aarch64">
</p>

# 🏢 OpenObserve Enterprise

Edición Enterprise de OpenObserve (`v1.2.0`) para logs, métricas y trazas. Conserva todo en `/data/openobserve`.

---

## 🚀 Instalación

<p align="center">
  <a href="https://my.home-assistant.io/redirect/supervisor_addon/?addon=3731c70d_openobserve-enterprise&repository_url=https%3A%2F%2Fgithub.com%2FDIAZGZA%2FSyslog-ASUS---OpenObserve"><img src="https://my.home-assistant.io/badges/supervisor_addon.svg" alt="Instalar OpenObserve Enterprise en Home Assistant" width="230"></a>
</p>

1. 🖱️ Pulsa el botón. Se abre **OpenObserve Enterprise** en tu Home Assistant y, si falta el repositorio, te propone añadirlo.
2. ⬇️ Pulsa **Instalar**. La primera vez tarda unos minutos, porque la imagen se prepara en tu equipo.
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

3. Busca **OpenObserve Enterprise** en la tienda e instálala.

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

### 📧 Correo para alertas (SMTP)

| Opción | Por defecto | Descripción |
| :--- | :--- | :--- |
| `smtp_enabled` | `false` | Activar el envío de correos. |
| `smtp_host` | — | Servidor de correo. |
| `smtp_port` | `587` | Puerto del servidor. |
| `smtp_user` | — | Usuario. |
| `smtp_password` | — | Contraseña. Muchos proveedores piden una **contraseña de aplicación**. |
| `smtp_from_email` | — | Dirección que aparece como remitente. |
| `smtp_encryption` | `starttls` | `starttls`, `tls` o `none`. |

---

## ✨ Funciones Enterprise

### 🤖 Análisis
- **Patrones de logs:** agrupa mensajes parecidos.
- **Correlación:** enlaza logs, métricas y trazas relacionadas.
- **Incidentes:** se crean a partir de las alertas.
- **Asistente con IA:** ayuda a buscar la causa de un problema.

### ⚡ Datos y rendimiento
- **Caché de agregaciones** para consultas pesadas.
- **Downsampling:** reduce la resolución de las métricas antiguas para ahorrar espacio.
- **Pipelines avanzados:** transforman datos con VRL y los reenvían a otros sistemas.

### 🔐 Seguridad
- **RBAC:** permisos por usuario y stream.
- **SSO:** OIDC, OAuth 2.0, SAML 2.0 y LDAP/AD.
- **Auditoría** de acciones y consultas.
- **Ocultación de datos sensibles**, como IP, tokens o contraseñas.

> Algunas funciones necesitan configuración adicional. Consulta la [documentación oficial](https://openobserve.ai/docs/).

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

Los archivos de la aplicación usan licencia **MIT**. El binario de **OpenObserve Enterprise** pertenece a OpenObserve Inc. y se rige por su **EULA**, que permite el uso gratuito en instalaciones propias hasta **50 GB de datos al día**. Consulta las condiciones vigentes en [openobserve.ai](https://openobserve.ai).

## 🆘 Ayuda

¿Has encontrado un fallo? Abre una [incidencia en GitHub](https://github.com/DIAZGZA/Syslog-ASUS---OpenObserve/issues). Antes de pegar un registro o una configuración, **borra contraseñas, tokens y comunidades SNMP**.
