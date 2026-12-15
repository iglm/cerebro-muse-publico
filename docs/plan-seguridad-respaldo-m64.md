# Plan aprobado M-64 — seguridad y respaldo (2026-12-13)

**Español · [English](plan-seguridad-respaldo-m64.en.md)**

Autor: Lucas Mateo Tabares Franco. Aprobado por Lucas 2026-12-13
08:10 Bogotá. Sin valores de claves en este documento ni en chat.

## Seguridad — lo que solo Lucas puede hacer (cuentas suyas)

Revocar/confirmar revocación, en este orden, y avisar «revocado»
sin pegar ningún valor:

1. Token amplio de GitHub pegado en Telegram de Raquel el
   2026-12-08: github.com/settings/tokens → revocar. (Lucas había
   dicho que no lo revocaría; el plan aprobado lo revierte.)
2. Token real de pypi.org pegado en chat el 2026-12-12, marcado
   quemado sin revocación confirmada: pypi.org/manage/account/token
   → revocar. Para M-39 generar token exclusivo de test.pypi.org,
   usuario literal `__token__`, guardado solo en página segura.
3. Clave de Consensus expuesta el 2026-12-10: quemada, nunca usar.
4. Contraseña compartida Obsidian/terminales web (2026-12-06):
   separar, una por servicio, guardadas en Vaultwarden.
5. Token bot Telegram (2026-10-31): rotar con BotFather si sigue
   vivo el mismo.

Regla permanente: chat = vidrio transparente. Claves solo por
Vaultwarden, página segura o `.env` cargado directo por SSH.
Escaneo 2026-12-13 de patrones de secretos en
gembridge-companion-go y respaldo-externo: 0 hallazgos.

## Respaldo externo — fuera de Drive

- Causa: cuota Drive excedida desde 2026-12-09 (~124 GiB usados
  contra 15 GiB); último paquete sano en Drive 2026-12-08.
- Paquete vigente verificado local: respaldo-datos-servidor-
  2026-12-13.tar.gz, 1.139.105.357 bytes, sha256
  079d2d6154392135d4f577c02414cac742d5f38c0f5670c801422da7d6c62986
  (re-verificado 2026-12-13 en dry-run).
- Script listo: `subir-respaldo-externo.sh` (rclone o aws-cli,
  S3-compatible, checksum, dry-run verificado). Credenciales solo
  por variables de entorno cargadas por SSH/.env.
- Falta decisión de Lucas (gasto/credenciales = freno por pieza):
  destino concreto — bucket R2/S3 barato o almacenamiento del plan
  Hostinger ya pago — y cargar sus credenciales por vía segura.
  Con eso, una corrida sube el paquete y sincronia-cerebro-diaria
  se reapunta: Drive solo entregables finales livianos.
- Nada se borró: copias locales 09–13/12 conservadas.
