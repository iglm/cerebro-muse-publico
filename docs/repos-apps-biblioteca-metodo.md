# Repos de apps - Biblioteca Lucas y metodo de creacion (2026-12-13)

**Español · [English](repos-apps-biblioteca-metodo.en.md)**

Lucas confirmo que Biblioteca Lucas v2.3 sirvio en su celular y ordeno crear dos repos:

- App: https://github.com/iglm/biblioteca-lucas-mateo (publico, MIT, main 58bfbbe2ac54ddce749e67f6575772d550408504, 14 archivos verificados byte-identicos por blob sha). Codigo Java puro, catalogo publico, build.sh con clave por entorno, assets/cola.json de ejemplo sanitizado (la foto real no se versiona).
- Metodo: https://github.com/iglm/metodo-creacion-apps (publico, MIT, main 970aaec07c171ceb413c9c05dd1d3621e92740f9, 7 archivos verificados byte-identicos). Errores de Biblioteca documentados, checklist de entrega, Android sin Gradle y Windows con Go.

Errores que no se repiten: ArrayAdapter simple_list_item_2 sin fieldId; entregar sin ejecutar la app; arreglar sin reproducir; clave de firma en texto plano en build.sh; foto de cola privada en repo/APK publico.

Pendiente honesto: rotar la clave de firma que estuvo en texto plano en el build.sh local y corregir en v2.4 handler que cierre limpio, validacion https de enlaces y limite de descarga.
