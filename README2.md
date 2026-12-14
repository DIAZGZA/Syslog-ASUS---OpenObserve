<p align="center">
  <img src="openobserve/logo.png" alt="OpenObserve & Syslog ASUS para Home Assistant" width="380">
</p>

# OpenObserve & Syslog ASUS — Repositorio de Complementos para Home Assistant

![amd64](https://img.shields.io/badge/amd64-yes-green)
![aarch64](https://img.shields.io/badge/aarch64-yes-green)

Este repositorio unifica dos complementos (*Add-ons*) diseñados para trabajar de forma conjunta en **Home Assistant OS** o **Supervised**, permitiendo desplegar tanto el servidor central de observabilidad como el colector de registros específico para routers ASUS:

1. **OpenObserve (`openobserve`):** Plataforma de observabilidad todo en uno para almacenar, consultar mediante SQL y graficar logs, métricas y trazas.
2. **Syslog ASUS -> OpenObserve (`syslog_openobserve`):** Colector ligero basado en **Fluent Bit** que recibe eventos Syslog (UDP/TCP) desde routers **ASUS** (Asuswrt y Asuswrt-Merlin) y los envía estructurados en formato JSON hacia OpenObserve.

---

## Instalación rápida del repositorio


<p align="center">
  <a href="https://my.home-assistant.io/redirect/supervisor_add_addon_repository/?repository_url=https%3A%2F%2Fgithub.com%2FDIAZGZA%2FSyslog-ASUS---OpenObserve">
    <img src="https://my.home-assistant.io/badges/supervisor_add_addon_repository.svg" alt="Abrir en Home Assistant">
  </a>
</p>


### Instalación manual

1. En Home Assistant, abre **Ajustes** -> **Complementos** -> **Tienda de complementos**.
2. Pulsa el menú superior derecho (**⋮**) -> **Repositorios** y añade la URL:
   ```text
   https://github.com/DIAZGZA/Syslog-ASUS---OpenObserve
   ```
3. Cierra la ventana y verás disponibles ambos complementos en la tienda para instalarlos.

---

## 1. Complemento: OpenObserve

Despliega un nodo local de [OpenObserve](https://github.com/openobserve/openobserve) dentro de Home Assistant, integrando sus datos dentro de las copias de seguridad del sistema.

* **Puertos de ingestión:** OTLP/HTTP y panel web en el puerto `5080`; OTLP/gRPC en el puerto `5081`.
* **Requisitos:** Arquitectura `amd64` o `aarch64` (como Raspberry Pi 4/5 con sistema de 64 bits). Se recomienda asignar al menos 1 GB de RAM disponible, ya que utiliza tablas en memoria.
* **Limitaciones conocidas:** No utiliza *Ingress* (se accede desde `http://<IP-DE-HA>:5080`) ni cifra el tráfico por TLS de forma nativa.
* **Más detalles:** Consulta la [documentación interna de OpenObserve](openobserve/DOCS.md).

---

<p align="center">
  <img src="https://raw.githubusercontent.com/DIAZGZA/Syslog-ASUS---OpenObserve/main/syslog_openobserve/logo.png" alt="Logo" width="400">
</p>


## 2. Complemento: Syslog ASUS -> OpenObserve

Puente basado en Fluent Bit que escucha directamente en la red del host (`host_network: true`) para evitar problemas de redirección UDP en Docker y facilita toda la configuración desde la pestaña gráfica del add-on.

* **Parser integrado:** Extrae automáticamente prioridad, fecha, proceso del router (`wlceventd`, `dnsmasq`, `kernel`), PID y mensaje.
* **Parámetros configurables:**
  * `parser`: Nombre del parser en `parsers.conf` (por defecto `asus-syslog`).
  * `port` y `mode`: Puerto y protocolo de escucha (por defecto `5140` y `udp`).
  * `openobserve_host` y `openobserve_port`: Dirección IP y puerto de OpenObserve (`5080`).
  * `nombre_stream`: Nombre de la tabla (*Stream*) destino dentro de la organización `default`.
  * `http_user` y `http_passwd`: Correo electrónico y contraseña del usuario de OpenObserve.
* **Ajuste en el router ASUS:** En **Registro del sistema -> Configuración general**, apunta el servidor remoto a la IP de Home Assistant, puerto `5140` y establece el filtro de urgencia en `info` o `notice`.
* **Guía avanzada (SQL y VRL):** Consulta la [documentación de Syslog ASUS](syslog_openobserve/DOCS.md).

---

## Créditos y agradecimientos

Este repositorio integra y adapta proyectos de la comunidad de código abierto:

* **Complemento base de OpenObserve:** Basado en el trabajo original de **Sm0by** ([Sm0by/ha-addon-openobserve](https://github.com/Sm0by/ha-addon-openobserve)).
* **Base de Fluent Bit para Home Assistant:** Inspirado en el complemento de **ablyler** ([ablyler/ha-addon-fluent-bit](https://github.com/ablyler/ha-addon-fluent-bit)), adaptado y ampliado con `host_network: true`, parser personalizado para routers ASUS y configuración dinámica de *Streams* desde la interfaz.

---

## Soporte y Licencia

* **Incidencias y mejoras:** [GitHub Issues](https://github.com).
* **Licencia:** Los archivos de configuración de este repositorio se distribuyen bajo licencia MIT. El binario incluido de OpenObserve está sujeto a la licencia GNU AGPL v3.
