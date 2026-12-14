<p align="center">
  <img src="https://raw.githubusercontent.com/DIAZGZA/Syslog-ASUS---OpenObserve/main/syslog_openobserve/logo.png" alt="Logo" width="200">
</p>



# Syslog ASUS -> OpenObserve (Home Assistant Add-on)

Este complemento (Add-on) para **Home Assistant OS** actúa como un puente ligero basado en **Fluent Bit** que recibe los registros del sistema (**Syslog** por UDP o TCP) de routers **ASUS** (compatible con firmware oficial Asuswrt y Asuswrt-Merlin) y los envía estructurados en formato JSON hacia una instancia de **OpenObserve**.

Ejecuta el contenedor en modo `host_network: true`, lo que permite abrir el puerto de escucha Syslog directamente en la IP de Home Assistant sin problemas de redirección en Docker y configurar todos los parámetros desde la interfaz web del complemento.

---

## Características principales

* **Multi-arquitectura:** Compatible con `aarch64` (Raspberry Pi 4/5, Home Assistant Green/Yellow) y `amd64` (Mini PCs, máquinas virtuales).
* **Parser integrado para ASUS:** Extrae automáticamente prioridad (`pri`), fecha y hora (`time`), servicio o proceso del router (`ident`, como `wlceventd`, `dnsmasq` o `kernel`), PID y mensaje (`message`).
* **100 % configurable desde la interfaz:** Permite definir puertos, protocolo (UDP/TCP), dirección de OpenObserve, nombre del *Stream* y credenciales sin editar archivos internos.

---

## Instalación

### Método 1: Instalación automática mediante repositorio (Recomendado)


<p align="center">
  <a href="https://my.home-assistant.io/redirect/supervisor_add_addon_repository/?repository_url=https%3A%2F%2Fgithub.com%2FDIAZGZA%2FSyslog-ASUS---OpenObserve">
    <img src="https://my.home-assistant.io/badges/supervisor_add_addon_repository.svg" alt="Abrir en Home Assistant">
  </a>
</p>


4. Cierra la ventana de repositorios, busca **Syslog ASUS -> OpenObserve** en la tienda y pulsa **Instalar**.

### Método 2: Instalación manual (Complemento local)

1. Accede al sistema de archivos de Home Assistant mediante **Studio Code Server**, **File Editor** o **Samba**.
2. Navega hasta la carpeta raíz `/addons` (al mismo nivel que `/config` y `/share`).
3. Descarga este repositorio y copia la carpeta completa `syslog_openobserve` dentro de `/addons/` (debe quedar como `/addons/syslog_openobserve/`).
4. Ve a **Ajustes** -> **Complementos** -> **Tienda de complementos**, pulsa `⋮` -> **Buscar actualizaciones**.
5. En la sección superior **Complementos locales**, selecciona **Syslog ASUS -> OpenObserve** y pulsa **Instalar**.

---


