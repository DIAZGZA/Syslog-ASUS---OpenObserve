<p align="center">
  <img src="https://raw.githubusercontent.com/DIAZGZA/Syslog-ASUS---OpenObserve/main/syslog_openobserve/logo.png" alt="Logo" width="200">
</p>


# Documentación: Syslog ASUS -> OpenObserve

Este complemento permite recibir los mensajes **Syslog** (UDP o TCP) enviados por tu router **ASUS** y reenviarlos en tiempo real a tu servidor **OpenObserve**.

---

## Cómo configurarlo

En la pestaña **Configuración** del complemento, rellena los siguientes campos:

- **`parser`**: Nombre del parser a utilizar. Déjalo en `asus-syslog` para routers ASUS.
- **`port`**: Puerto de escucha en Home Assistant (por defecto `5140`).
- **`mode`**: Protocolo de red (`udp` o `tcp`). Los routers ASUS utilizan `udp`.
- **`openobserve_host`**: Dirección IP o nombre de dominio de tu servidor OpenObserve (ej. `192.168.50.126`).
- **`openobserve_port`**: Puerto web de OpenObserve (por defecto `5080`).
- **`nombre_stream`**: Nombre del flujo (*Stream*) donde se guardarán los datos en OpenObserve (ej. `asus_router`).
- **`http_user`**: Correo electrónico del usuario de OpenObserve con permisos de escritura.
- **`http_passwd`**: Contraseña de dicho usuario en OpenObserve.

Tras guardar los cambios, inicia el complemento desde la pestaña **Información**.

---

## Ajustes en el router ASUS

1. Accede al panel web de tu router ASUS y entra en **Registro del sistema** -> **Configuración general**.
2. En **Servidor de registro remoto**, escribe la **IP de Home Assistant**.
3. En **Remote Log Server Port**, indica el mismo puerto configurado arriba (`5140`).
4. En **Default message log level** y **Log only messages more urgent than**, selecciona **`info`** o **`notice`** para capturar conexiones Wi-Fi y asignaciones DHCP.
5. Pulsa **Aplicar**.

---

## Solución de problemas

- **No llegan registros a OpenObserve:** Comprueba que en el router el nivel de urgencia no esté en `alert` o `emerg`, y verifica en la pestaña **Registro** del complemento que no haya errores de autenticación (`HTTP status=401`) o conexión (`404`).
- **Puerto ocupado:** Si otro servicio de Home Assistant ya utiliza el puerto elegido, cambia el parámetro `port` tanto en el complemento como en el router.
