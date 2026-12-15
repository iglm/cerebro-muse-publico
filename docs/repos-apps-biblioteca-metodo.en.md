# App repos - Biblioteca Lucas and creation method (2026-12-13)

**Español: [repos-apps-biblioteca-metodo.md](repos-apps-biblioteca-metodo.md) · English**

Lucas confirmed that Biblioteca Lucas v2.3 worked on his phone and ordered creating two repos:

- App: https://github.com/iglm/biblioteca-lucas-mateo (public, MIT, main 58bfbbe2ac54ddce749e67f6575772d550408504, 14 files verified byte-identical by blob sha). Pure Java code, public catalog, build.sh with key from environment, assets/cola.json sanitized example (the real photo is not versioned).
- Method: https://github.com/iglm/metodo-creacion-apps (public, MIT, main 970aaec07c171ceb413c9c05dd1d3621e92740f9, 7 files verified byte-identical). Biblioteca errors documented, delivery checklist, Android without Gradle and Windows with Go.

Errors not to repeat: ArrayAdapter simple_list_item_2 without fieldId; delivering without running the app; fixing without reproducing; signing key in plain text in build.sh; private queue photo in public repo/APK.

Honest pending item: rotate the signing key that was in plain text in the local build.sh and fix in v2.4 a handler that closes cleanly, https validation of links and download limit.
