# Auditoría de repositorios jóvenes de agentes de IA (2026-12-15)

Método reutilizable para encontrar PR útiles sin spam:

1. Buscar por API: tema de agentes/MCP, creado en los últimos ~6 meses,
   push en la última semana, 50–5000 estrellas, licencia permisiva.
2. Filtrar por tamaño abordable y dominio que la casa domine
   (Go/Python/TypeScript, CLI/MCP, memoria de agentes, datos).
3. Verificar duplicados en vivo antes de tocar código: en esta pasada,
   4 de 6 issues atractivos ya tenían PR abierto el mismo día.
4. Reproducir la falla con un test que falle antes del fix; corregir solo
   el archivo acotado que el issue permite; tests herméticos nuevos.
5. Preparar el paquete PR completo (título, descripción humanizada,
   archivos, reproducción, verificación) y abrirlo solo con aprobación
   expresa por pieza.

Resultado de la pasada: 59 candidatos únicos, 8 evaluados a fondo,
2 PR preparados y verificados localmente en un repo Go de memoria de
agentes (BOM en lectores JSON, URI file:// sin decodificar, timestamps
string ignorados, rutas de entorno sin normalizar). Una falla de suite
preexistente al correr como root quedó documentada, no disimulada.
