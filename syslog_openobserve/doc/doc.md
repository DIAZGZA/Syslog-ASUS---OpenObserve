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
