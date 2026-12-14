<p align="center">
  <img src="https://raw.githubusercontent.com/DIAZGZA/Syslog-ASUS---OpenObserve/main/syslog_openobserve/logo.png" alt="Logo" width="200">
</p>

# Syslog ASUS -> OpenObserve (Home Assistant Add-on)

<p align="center">
  <a href="https://my.home-assistant.io/redirect/supervisor_add_addon_repository/?repository_url=https%3A%2F%2Fgithub.com%2FDIAZGZA%2FSyslog-ASUS---OpenObserve">
    <img src="https://my.home-assistant.io/badges/supervisor_add_addon_repository.svg" alt="Abrir en Home Assistant">
  </a>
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

1. En Home Assistant, ve a **Ajustes** -> **Complementos** -> **Tienda de complementos**.
2. Pulsa el menú de tres puntos (`⋮`) en la esquina superior derecha y selecciona **Repositorios**.
3. Pega la URL de este repositorio y pulsa **Añadir**:
   ```text
   https://github.com
   ```
4. Cierra la ventana de repositorios, busca **Syslog ASUS -> OpenObserve** en la tienda y pulsa **Instalar**.

### Método 2: Instalación manual (Complemento local)

1. Accede al sistema de archivos de Home Assistant mediante **Studio Code Server**, **File Editor** o **Samba**.
2. Navega hasta la carpeta raíz `/addons` (al mismo nivel que `/config` y `/share`).
3. Descarga este repositorio y copia la carpeta completa `syslog_openobserve` dentro de `/addons/` (debe quedar como `/addons/syslog_openobserve/`).
4. Ve a **Ajustes** -> **Complementos** -> **Tienda de complementos**, pulsa `⋮` -> **Buscar actualizaciones**.
5. En la sección superior **Complementos locales**, selecciona **Syslog ASUS -> OpenObserve** y pulsa **Instalar**.

---

## Configuración básica

Antes de iniciar el complemento por primera vez, entra en su pestaña **Configuración** y rellena los siguientes parámetros:

| Parámetro | Ejemplo / Por defecto | Descripción |
| :--- | :--- | :--- |
| **`parser`** | `asus-syslog` | Nombre del parser definido en `parsers.conf` para interpretar las líneas del router. |
| **`port`** | `5140` | Puerto local de Home Assistant donde escuchará el servidor Syslog. |
| **`mode`** | `udp` | Protocolo de transporte (`udp` o `tcp`). Los routers ASUS usan `udp` por defecto. |
| **`openobserve_host`** | `192.168.50.126` | Dirección IP o dominio de tu servidor OpenObserve. |
| **`openobserve_port`** | `5080` | Puerto HTTP de OpenObserve. |
| **`nombre_stream`** | `asus_router` | Nombre del flujo (*Stream*) donde se almacenarán los logs dentro de la organización `default`. |
| **`http_user`** | `usuario@dominio.com` | Correo electrónico del usuario de OpenObserve con permisos de escritura. |
| **`http_passwd`** | `••••••••` | Contraseña del usuario de OpenObserve. |

Pulsa **Guardar** y ve a la pestaña **Información** para pulsar **Iniciar**.

### Configuración en el router ASUS

1. Accede al panel de administración de tu router ASUS (ej. `http://192.168.50.1`).
2. En el menú lateral izquierdo, entra en **Registro del sistema** (*System Log*) -> **Configuración general**.
3. Configura los siguientes campos:
   * **Servidor de registro remoto:** La dirección IP de tu servidor Home Assistant.
   * **Remote Log Server Port:** `5140` (debe coincidir con el parámetro `port` del complemento).
   * **Default message log level:** `info` o `notice`.
   * **Log only messages more urgent than:** `info` o `notice` *(evita `alert` o `emerg`, ya que filtrarían la actividad normal de Wi-Fi y DHCP)*.
4. Pulsa **Aplicar** al final de la página.

---

## Guía avanzada de configuración y uso

### 1. Consultas SQL en OpenObserve (Wi-Fi y DHCP)

Una vez que los registros empiecen a entrar en el stream configurado (`asus_router`), puedes filtrar las conexiones y desconexiones de dispositivos activando el modo **SQL** en la pestaña **Registros** (*Logs*) de OpenObserve:

```sql
SELECT 
  _timestamp,
  ident AS servicio,
  CASE 
    WHEN message LIKE '%ASSOC%' THEN 'Conexión Wi-Fi'
    WHEN message LIKE '%DISASSOC%' OR message LIKE '%DEAUTH%' THEN 'Desconexión Wi-Fi'
    WHEN message LIKE '%DHCPACK%' THEN 'IP Asignada (DHCP)'
    ELSE 'Otro'
  END AS evento,
  message AS detalle
FROM "asus_router"
WHERE ident IN ('wlceventd', 'dnsmasq', 'dnsmasq-dhcp')
  AND (
    message LIKE '%ASSOC%' 
    OR message LIKE '%DISASSOC%' 
    OR message LIKE '%DEAUTH%' 
    OR message LIKE '%DHCPACK%'
  )
ORDER BY _timestamp DESC
```

### 2. Extracción automática de IP, MAC y Hostname mediante VRL

Para convertir el mensaje de texto plano del router en columnas estructuradas (`mac`, `ip`, `dispositivo`, `tipo_evento`), crea una función **VRL** en OpenObserve (**Pipelines -> Funciones**) y asóciala a tu stream:

```coffee
# Extraer dirección MAC
.mac = parse_regex(.message, r'(?P<mac>([0-9a-fA-F]{2}:){5}[0-9a-fA-F]{2})').mac ?? null

# Extraer dirección IP local
.ip = parse_regex(.message, r'(?P<ip>[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3})').ip ?? null

# Extraer nombre del dispositivo en asignaciones DHCP
dhcp_info = parse_regex(.message, r'DHCPACK\([^)]+\)\s+[0-9.]+\s+[0-9a-fA-F:]+\s+(?P<nombre\(>\S+\))') ?? {}
if exists(dhcp_info.nombre) {
    .dispositivo = dhcp_info.nombre
}

# Clasificar el evento
if contains(string!(.message), "DISASSOC") || contains(string!(.message), "DEAUTH") {
    .tipo_evento = "Desconexion_WiFi"
} else if contains(string!(.message), "ASSOC") {
    .tipo_evento = "Conexion_WiFi"
} else if contains(string!(.message), "DHCPACK") {
    .tipo_evento = "DHCP_IP"
}
.
```

### 3. Personalización del Parser o de la Organización

* **Cambiar de organización en OpenObserve:** Por defecto, el complemento envía los datos a `/api/default/<nombre_stream>/_json`. Si utilizas una organización distinta a `default`, edita la línea `URI` en el archivo `syslog_openobserve/run.sh`.
* **Añadir nuevos formatos de Syslog:** Puedes añadir bloques `[PARSER]` adicionales en `syslog_openobserve/parsers.conf` (por ejemplo, `syslog-rfc5424` o parsers personalizados para switches/APs) y seleccionar su nombre en el campo **`parser`** desde la configuración del complemento.
* **Routers sin selector de puerto:** Si usas un router antiguo que envía obligatoriamente al puerto `514`, cambia el parámetro **`port`** a `514` en la pestaña de configuración del add-on (asegurándote de que ningún otro servicio en Home Assistant esté ocupando ese puerto).
