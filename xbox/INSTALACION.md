# Instalar Chase Xbox (un paso, sin tocar tus juegos)

Necesitas: tu Xbox con Modo Desarrollador activado con tus credenciales de
desarrollador, y un celular o PC en la misma red de la casa.

1. En la Xbox abre **Dev Mode** y entra a **Dev Home**. Anota la **IP** que
   muestra (algo como `192.168.1.50`). Activa el acceso remoto si te lo pide
   (Remote Access Settings) y ponle usuario y clave al portal.
2. En el celular o PC abre `https://<esa-IP>:11443` y acepta el aviso de
   certificado (es el certificado local de tu propia consola). Entra con el
   usuario y clave del portal.
3. Primero la confianza: en el portal, **Certificates** (o la opción de
   instalar certificado) sube **`ChaseXbox-dev.cer`**.
4. Luego la app: **My games & apps → Add**, elige
   **`ChaseXbox-0.38.0.0-x64.msix`** y pulsa **Start/Install**. No necesita
   dependencias.
5. En Dev Home abre **Chase Xbox**. La primera vez, en **Ajustes** pega el
   token que te da `/api` en Telegram y pulsa **Guardar y probar conexión**:
   arriba debe decir «Conectado a tu Chase». Ya puedes conversar con la
   cruceta y la **A**; la **Y** te lleva a escribir y la **B** vuelve.

Para jugar como siempre: **Salir del Modo Desarrollador** en Dev Home (sin
marcar desinstalar apps). Tus juegos, partidas y compras quedan intactos;
Chase te espera en Dev Mode cuando vuelvas.

Si algo falla, dime el mensaje exacto que muestra el portal o la app y lo
reparamos sobre ese error, no a ciegas.
