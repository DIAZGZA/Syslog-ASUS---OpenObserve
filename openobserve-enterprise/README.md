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

# 🏢 OpenObserve Enterprise para Home Assistant

La edición **Enterprise** de OpenObserve para logs, métricas y trazas, en tu propio Home Assistant.

> [!TIP]
> 🎁 Es gratuita en instalaciones propias hasta **50 GB de datos al día**, sin clave de licencia ni tarjeta.

## ✨ Qué añade a la edición normal

| | Funciones |
| :---: | :--- |
| 🤖 | **Análisis:** patrones de logs, correlación entre señales, incidentes y asistente con IA |
| ⚡ | **Rendimiento:** caché de consultas, reducción de resolución de métricas antiguas y pipelines avanzados |
| 🔐 | **Seguridad:** roles (RBAC), inicio de sesión único (SSO), auditoría y ocultación de datos sensibles |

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

> [!IMPORTANT]
> No la ejecutes a la vez que **OpenObserve**: usan los mismos puertos.

---

## 📖 Documentación completa

Está en la pestaña **Documentación** de la aplicación y en [DOCS.md](https://github.com/DIAZGZA/Syslog-ASUS---OpenObserve/blob/main/openobserve-enterprise/DOCS.md).

## 📄 Licencia

Los archivos de la aplicación usan licencia **MIT**. El binario de **OpenObserve Enterprise** pertenece a OpenObserve Inc. y se rige por su **EULA**, que permite el uso gratuito en instalaciones propias hasta **50 GB de datos al día**. Consulta las condiciones vigentes en [openobserve.ai](https://openobserve.ai).
