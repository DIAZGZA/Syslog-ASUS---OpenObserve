# OpenObserve Enterprise Add-on para Home Assistant OS


<p align="center">
  <img src="https://raw.githubusercontent.com/DIAZGZA/Syslog-ASUS---OpenObserve/main/openobserve-enterprise/logo.png" alt="Logo" width="400">
</p>




Complemento (Add-on) para **Home Assistant OS (HAOS)** que despliega **OpenObserve Enterprise Edition (`v1.2.0`)**, una plataforma nativa en la nube de alto rendimiento escrita en Rust para la observabilidad unificada de **logs, métricas, trazas (OTLP) y RUM**.

> **Licencia gratuita hasta 50 GB/día:** La edición Enterprise autoalojada (Self-Hosted) es **completamente gratuita hasta un volumen de ingesta de 50 GB diarios**, sin necesidad de introducir claves de licencia ni tarjetas de crédito.

---

## Características de la Edición Enterprise (Nivel Gratuito 50 GB/día)

Además de todas las funciones base de la versión Open Source (SQL, PromQL, dashboards personalizados, alertas y compresión columnar Parquet), esta edición desbloquea las siguientes capacidades avanzadas:

### 1. Inteligencia Artificial y Análisis Avanzado
* **Detección de Patrones de Logs (*Log Patterns*):** Agrupación automática de mensajes similares y detección de anomalías en tiempo real.
* **Correlación Automática:** Vinculación directa entre logs, métricas y trazas relacionadas.
* **Gestión de Incidentes:** Creación y seguimiento estructurado de incidentes a partir de alertas disparadas.
* **Asistente SRE Agent y Autobot:** Diagnóstico de causa raíz (RCA) asistido por IA sobre tus señales de observabilidad.

### 2. Rendimiento y Gestión de Datos
* **Consultas Ultra Rápidas:** Optimizador avanzado de consultas, caché de agregaciones y *TopK Aggregation* (hasta 100 veces más rápido en consultas complejas).
* **Downsampling Automático de Métricas:** Reducción automática de resolución histórica para conservar métricas a largo plazo ocupando mínimo espacio.
* **Pipelines Avanzados y Destinos Remotos:** Transformación mediante funciones VRL y reenvío de datos procesados a sistemas externos.
* **Retención Extendida y Búsqueda Federada:** Gestión flexible de retención de datos y consultas unificadas entre múltiples nodos o clústeres (*Super Cluster*).

### 3. Seguridad, Control de Acceso y Auditoría
* **Control de Acceso Basado en Roles (RBAC):** Creación de roles personalizados y permisos granulares por usuario y stream.
* **Inicio de Sesión Único (SSO):** Integración con proveedores de identidad mediante OIDC, OAuth 2.0, SAML 2.0 y LDAP/AD (Authentik, Keycloak, Google, GitHub, Azure Entra, etc.).
* **Registros de Auditoría Inmutables (*Audit Trail*):** Trazabilidad completa de todas las acciones, cambios y consultas realizadas en el sistema.
* **Enmascaramiento de Datos Sensibles (SDR):** Redacción automática de información privada (IPs, tokens, contraseñas o PII) tanto en la ingesta como en las consultas.
* **Limitación de Tasa (*Rate Limiting*):** Control del flujo de peticiones API para proteger la instancia frente a saturaciones.

---

## Instalación en Home Assistant OS

1. En tu interfaz de Home Assistant, ve a **Ajustes** > **Complementos** > **Tienda de complementos**.
2. Pulsa el icono de menú superior derecho (**⋮**) y selecciona **Repositorios**.
3. Añade la URL de este repositorio:
   ```text
   https://github.com
   ```
4. Haz clic en **Añadir** y cierra la ventana.
5. Busca **OpenObserve Enterprise** en la tienda de complementos, entra en él y pulsa **Instalar** *(la primera instalación compilará la imagen localmente y puede tardar unos minutos)*.

---

## Configuración del Add-on

Antes de iniciar el complemento por primera vez, ve a la pestaña **Configuración** y establece tus credenciales de administrador:

| Opción | Descripción | Valor por defecto |
| :--- | :--- | :--- |
| `root_email` | Correo electrónico del usuario administrador principal | `""` *(Obligatorio)* |
| `root_password` | Contraseña de acceso a la interfaz web | `""` *(Obligatorio)* |
| `retention_days` | Días de retención local de logs y métricas | `30` |
| `log_level` | Nivel de detalle de los registros internos (`info`, `warn`, `error`, `debug`) | `info` |
| `telemetry` | Envío de telemetría anónima de uso a OpenObserve | `false` |
| `env_vars` | Lista opcional de variables de entorno adicionales (`ZO_*`) | `[]` |

---

## Puertos y Acceso

* **Interfaz Web y API HTTP (Ingesta JSON / OTLP / Prometheus):** `5080/tcp`
  * Acceso web: `http://IP_HOME_ASSISTANT:5080/web/`
* **Ingesta gRPC (OpenTelemetry):** `5081/tcp`

---

## Arquitecturas Soportadas

Este complemento soporta compilación nativa para:
* **`amd64`** (Mini PCs Intel/AMD, máquinas virtuales x86_64)
* **`aarch64`** (Raspberry Pi 4/5, Home Assistant Green/Yellow, ODROID)
