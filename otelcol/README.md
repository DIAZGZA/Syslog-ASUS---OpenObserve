<p align="center">
  <img src="logo.png" alt="Logo" width="400">
</p>

# Complemento OpenTelemetry Collector para Home Assistant

[![Añadir repositorio a Home Assistant](https://home-assistant.io)](https://home-assistant.io)

Complemento personalizado de **OpenTelemetry Collector** compilado con soporte nativo para **MQTT**, **SNMP (v2c)** y **OTLP**, diseñado para recolectar métricas, registros y trazas de Home Assistant y routers ASUS y enviarlos a **OpenObserve Enterprise**.

---

## Resumen de Funcionamiento

Este complemento construye su propia distribución de OpenTelemetry mediante *OpenTelemetry Collector Builder (OCB)*, combinando receptores oficiales con un módulo local para MQTT:

1. **Receptor MQTT (`mqttreceiver`):** Escucha temas del broker (como `core-mosquitto`) y convierte cargas JSON, números o booleanos en métricas o registros.
2. **Receptor SNMP (`snmpreceiver`):** Consulta periódicamente mediante SNMP v2c (puerto UDP 161) el tiempo encendido, estado de puertos y tráfico de entrada/salida de routers ASUS o switches.
3. **Receptores OTLP y Prometheus:** Recibe telemetría directa por gRPC (`4317/tcp`), HTTP (`4318/tcp`) y métricas *scrape*.
4. **Arquitectura por capas:** Al iniciar, fusiona en orden la autocomprobación interna, la configuración visual (MQTT, SNMP y exportadores) y el bloque opcional `extra_config`. Los cambios se aplican tras pulsar **Guardar** y **Reiniciar**.

---

## Instalación en Home Assistant

1. Abre **Ajustes -> Complementos -> Tienda de complementos**.
2. Pulsa el menú superior derecho (**⋮**) -> **Repositorios** y añade:
   ```text
   https://github.com/DIAZGZA/Syslog-ASUS---OpenObserve
   ```
3. Busca **OpenTelemetry Collector** e instálalo (compila localmente para `amd64` y `aarch64`, por lo que el primer arranque tardará unos minutos).

---

## Conexión con OpenObserve Enterprise

Para enviar las métricas y logs recogidos hacia tu complemento **OpenObserve Enterprise** dentro de Home Assistant:

1. Entra en la web de **OpenObserve Enterprise** (`http://IP_HA:5080/web/`).
2. Ve a **Data sources -> Custom -> OpenTelemetry (OTLP)** y copia la cabecera `Authorization` (`Basic ...`).
3. En Home Assistant, abre **OpenTelemetry Collector -> Configuración -> ⋮ (Editar en YAML)** y configura el exportador `otlphttp`:

```yaml
exporters:
  - type: otlphttp
    endpoint: "http://local-openobserve:5080/api/default"
    headers:
      - "Authorization=Basic TU_TOKEN_BASE64"
```

4. *(Opcional)* Activa `snmp.enabled: true` indicando la IP de tu router (`192.168.1.1`) y comunidad (`public`), guarda y reinicia.

---

## Seguridad y Arquitectura

* **Confinamiento AppArmor:** Ejecuta un perfil `apparmor.txt` dedicado que restringe los permisos del colector en el sistema anfitrión.
* **Plataformas soportadas:** `amd64` y `aarch64` (64 bits).
* **Documentación completa:** Consulta [`otelcol/DOCS.md`](otelcol/DOCS.md) para ver ejemplos de pipelines duales y OIDs avanzados.

---

## Créditos y Licencia

* Basado en el proyecto original de **Jordan Simonovski** (`jordan-simonovski/ha-otelcol`), adaptado e integrado en el ecosistema de observabilidad de **DIAZGZA** (`Syslog-ASUS---OpenObserve`) con soporte visual para SNMP y exportación directa a OpenObserve.
* Distribuido bajo licencia **Apache-2.0**.
