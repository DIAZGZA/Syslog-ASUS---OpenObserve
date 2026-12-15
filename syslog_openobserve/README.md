<p align="center">
  <img src="https://raw.githubusercontent.com/DIAZGZA/Syslog-ASUS---OpenObserve/main/syslog_openobserve/icon.png" alt="Icono de Syslog ASUS -> OpenObserve" width="96">
</p>
<p align="center">
  <img src="https://raw.githubusercontent.com/DIAZGZA/Syslog-ASUS---OpenObserve/main/syslog_openobserve/logo.png" alt="Logo de Syslog ASUS -> OpenObserve" width="128">
</p>

<p align="center">
  <img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2FDIAZGZA%2FSyslog-ASUS---OpenObserve%2Fmain%2Fsyslog_openobserve%2Fconfig.yaml&query=%24.version&label=versi%C3%B3n&color=41BDF5" alt="Versión">
  <img src="https://img.shields.io/badge/amd64-s%C3%AD-success" alt="amd64">
  <img src="https://img.shields.io/badge/aarch64-s%C3%AD-success" alt="aarch64">
</p>

# 📝 Syslog ASUS → OpenObserve

Recibe los **logs de tu router ASUS** y los envía ordenados a **OpenObserve**. Usa **Fluent Bit**, que consume muy poco.

## ✨ Qué ofrece

- 📶 Compatible con **Asuswrt** y **Asuswrt-Merlin**
- 🧰 Compatible con **Scribe / syslog-ng**
- 🧩 Separa cada mensaje en servicio, PID, equipo y texto
- 🌐 Escucha por **UDP o TCP** en el puerto que elijas
- 🖱️ Todo se configura desde la interfaz

---

## 🚀 Instalación

<p align="center">
  <a href="https://my.home-assistant.io/redirect/supervisor_addon/?addon=3731c70d_syslog_openobserve&repository_url=https%3A%2F%2Fgithub.com%2FDIAZGZA%2FSyslog-ASUS---OpenObserve"><img src="https://my.home-assistant.io/badges/supervisor_addon.svg" alt="Instalar Syslog ASUS -> OpenObserve en Home Assistant" width="230"></a>
</p>

1. 🖱️ Pulsa el botón. Se abre **Syslog ASUS -> OpenObserve** en tu Home Assistant y, si falta el repositorio, te propone añadirlo.
2. ⬇️ Pulsa **Instalar**.
3. ⚙️ Rellena la pestaña **Configuración** y pulsa **Guardar**.
4. ▶️ En **Información**, pulsa **Iniciar**.

<details>
<summary>🔧 ¿El botón no funciona? Instalación manual</summary>

1. Ve a **Ajustes → Aplicaciones → Instalar aplicación**. En versiones antiguas: **Ajustes → Complementos → Tienda de complementos**.
2. Abre **⋮ → Repositorios** y añade:

```text
https://github.com/DIAZGZA/Syslog-ASUS---OpenObserve
```

3. Busca **Syslog ASUS -> OpenObserve** en la tienda e instálala.

</details>

---

## ⚡ Configuración rápida

1. ⚙️ En la aplicación, pon la IP de OpenObserve, el nombre del stream y tus credenciales.
2. 📶 En el router, ve a **Registro del sistema → Configuración general** y escribe la **IP de Home Assistant** y el puerto `5140`.
3. 🔭 En OpenObserve, abre **Logs** y elige tu stream.

---

## 📖 Documentación completa

Está en la pestaña **Documentación** de la aplicación y en [DOCS.md](https://github.com/DIAZGZA/Syslog-ASUS---OpenObserve/blob/main/syslog_openobserve/DOCS.md).

## 🙏 Créditos

Inspirado en [ablyler/ha-addon-fluent-bit](https://github.com/ablyler/ha-addon-fluent-bit), con un parser propio para routers ASUS. Licencia **MIT**.
