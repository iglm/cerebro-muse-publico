# Lightpanda como respaldo de lectura web (2026-12-23)

Navegador sin interfaz para agentes (AGPL-3.0) probado en aislamiento:
bubblewrap, HOME sintetico, sin credenciales, red solo por proxy local
de lista blanca. Ejecuta JavaScript y entrega Markdown limpio de paginas
publicas respetando robots.txt (example.com 1,4-2,1 s / 86 MB;
sitio propio 3,2-3,5 s / 243 MB, binario de depuracion). No reemplaza la
lectura oficial de X con xkit: X lo bloquea por robots y no se evade.
Uso como proceso externo de respaldo, sin mezclar codigo AGPL en
proyectos MIT. La construccion optimizada requiere mas memoria que una
celda de 6 GiB; construir en servidor o usar binario oficial verificado.
