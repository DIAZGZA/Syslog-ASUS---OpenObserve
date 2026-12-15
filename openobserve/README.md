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

# 🔭 OpenObserve para Home Assistant

Guarda, busca y dibuja los **logs, métricas y trazas** de tu red en tu propio Home Assistant.

## ✨ Qué ofrece

- 🔍 Búsqueda de logs con **SQL**
- 📈 Métricas, gráficas y paneles
- 🔔 Alertas
- 📥 Entrada de datos por **OTLP** (HTTP y gRPC)
- 💾 Datos incluidos en las copias de seguridad de Home Assistant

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

> [!IMPORTANT]
> No la ejecutes a la vez que **OpenObserve Enterprise**: usan los mismos puertos.

---

## 📖 Documentación completa

Está en la pestaña **Documentación** de la aplicación y en [DOCS.md](https://github.com/DIAZGZA/Syslog-ASUS---OpenObserve/blob/main/openobserve/DOCS.md).

## 📄 Licencia

Incluye el binario oficial de OpenObserve sin modificar, con licencia [AGPL v3](https://github.com/openobserve/openobserve/blob/main/LICENSE). Los archivos de la aplicación usan licencia MIT. Basado en [Sm0by/ha-addon-openobserve](https://github.com/Sm0by/ha-addon-openobserve).
