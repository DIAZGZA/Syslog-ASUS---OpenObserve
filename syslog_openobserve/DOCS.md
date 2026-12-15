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

Recibe los logs de tu router ASUS y los envía a OpenObserve en tiempo real.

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

## ⚙️ Configuración

| Opción | Por defecto | Descripción |
| :--- | :--- | :--- |
| `parser` | `asus-syslog` | 🧩 Formato de los mensajes. No lo cambies para routers ASUS. |
| `port` | `5140` | 🚪 Puerto en el que escucha Home Assistant. |
| `mode` | `udp` | 📶 `udp` o `tcp`. Los routers ASUS usan `udp`. |
| `openobserve_host` | IP de ejemplo | 🌐 **Cámbiala** por la IP de tu OpenObserve, sin `http://`. |
| `openobserve_port` | `5080` | 🚪 Puerto de OpenObserve. |
| `nombre_stream` | `asus_router` | 🗂️ Nombre con el que verás los logs en OpenObserve. |
| `http_user` | — | 📧 Correo de tu usuario de OpenObserve. |
| `http_passwd` | — | 🔑 Contraseña de ese usuario. |

> [!TIP]
> Si OpenObserve está en el mismo Home Assistant, pon en `openobserve_host` la IP de Home Assistant.

---

## 📶 Ajustes en el router ASUS

1. Entra en la web del router y abre **Registro del sistema → Configuración general**.
2. Rellena estos campos:

| Campo | Valor |
| :--- | :--- |
| Servidor de registro remoto | 🏠 IP de Home Assistant |
| Puerto del servidor remoto | `5140` |
| Nivel de registro predeterminado | `info` o `notice` |
| Registrar solo mensajes más urgentes que | `info` o `notice` |

3. Pulsa **Aplicar**.

> [!WARNING]
> No elijas `alert` ni `emerg`: dejarías de ver la actividad normal de Wi-Fi y DHCP.

---

## 🧰 Asuswrt-Merlin con Scribe (syslog-ng)

Si usas **Scribe**, es syslog-ng quien debe enviar los logs. Conéctate al router por SSH y crea el archivo `/opt/etc/syslog-ng.d/A00remote`. Cambia `IP_DE_HOME_ASSISTANT` por la tuya:

```text
template t_openobserve {
    template("<${PRI}>${DATE} ${MSGHDR}${MESSAGE}\n");
};

destination log_server {
    udp("IP_DE_HOME_ASSISTANT" port(5140) template(t_openobserve) time-zone("UTC"));
};

log {
    source(src);
    destination(log_server);
};
```

Después, reinicia syslog-ng desde el menú de `scribe` y comprueba que sigue en marcha.

---

## 🔍 Consulta SQL: Wi-Fi y DHCP

En OpenObserve, abre **Logs**, activa el modo **SQL** y pega esta consulta. Cambia `asus_router` si tu stream tiene otro nombre:

```sql
SELECT
  _timestamp,
  ident AS servicio,
  CASE
    WHEN message ILIKE '%DISASSOC%' OR message ILIKE '%DEAUTH%' THEN 'Desconexión Wi-Fi'
    WHEN message ILIKE '%ASSOC%' THEN 'Conexión Wi-Fi'
    WHEN message LIKE '%DHCPACK%' THEN 'IP asignada (DHCP)'
    ELSE 'Otro'
  END AS evento,
  message AS detalle
FROM "asus_router"
WHERE ident IN ('wlceventd', 'dnsmasq', 'dnsmasq-dhcp')
  AND (
    message ILIKE '%ASSOC%'
    OR message ILIKE '%DEAUTH%'
    OR message LIKE '%DHCPACK%'
  )
ORDER BY _timestamp DESC
```

---

## 🧪 Separar MAC, IP y dispositivo (VRL)

Crea una función **VRL** en **Pipelines → Functions** de OpenObserve y asóciala a tu stream:

```coffee
msg = string(.message) ?? ""

# 🔎 Dirección MAC
m, err = parse_regex(msg, r'(?P<mac>(?:[0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2})')
if err == null { .mac = m.mac }

# 🌐 Dirección IP
i, err = parse_regex(msg, r'(?P<ip>\d{1,3}(?:\.\d{1,3}){3})')
if err == null { .ip = i.ip }

# 💻 Nombre del dispositivo (DHCP)
d, err = parse_regex(msg, r'DHCPACK\([^)]+\) \S+ \S+ (?P<nombre>\S+)')
if err == null { .dispositivo = d.nombre }

# 🏷️ Tipo de evento
if contains(msg, "DISASSOC", case_sensitive: false) || contains(msg, "DEAUTH", case_sensitive: false) {
  .tipo_evento = "Desconexion_WiFi"
} else if contains(msg, "ASSOC", case_sensitive: false) {
  .tipo_evento = "Conexion_WiFi"
} else if contains(msg, "DHCPACK") {
  .tipo_evento = "DHCP_IP"
}
.
```

---

## 🛠️ Personalización

- 🏢 **Otra organización:** los logs van a `default`. Para cambiarla, edita la línea `URI` de `run.sh`.
- 🧩 **Otro formato:** añade un bloque `[PARSER]` a `parsers.conf` y escribe su nombre en `parser`.
- 🚪 **Router sin selector de puerto:** pon `514` en `port`, si ese puerto está libre.

> Para editar esos archivos tienes que instalar la aplicación como local, desde la carpeta `/addons`.

---

## 🩺 Solución de problemas

| Problema | Qué hacer |
| :--- | :--- |
| 📭 No llega nada | Revisa la IP y el puerto en el router, y que el nivel no sea `alert` ni `emerg`. |
| 🚫 `HTTP status=401` | El correo o la contraseña de OpenObserve no son correctos. |
| ❓ `HTTP status=404` | Revisa `openobserve_host` y `openobserve_port`. |
| 🔁 Puerto ocupado | Cambia `port` en la aplicación y también en el router. |
| 🕐 Los logs salen con otra hora | Actualiza a la versión `1.0.7` o posterior. |

## 🆘 Ayuda

¿Has encontrado un fallo? Abre una [incidencia en GitHub](https://github.com/DIAZGZA/Syslog-ASUS---OpenObserve/issues). Antes de pegar un registro o una configuración, **borra contraseñas, tokens y comunidades SNMP**.
