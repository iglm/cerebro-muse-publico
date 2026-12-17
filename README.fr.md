<p align="center"><img src="assets/readme-hero.svg" alt="Cerveau public Muse — Lucas Mateo Tabares Franco" width="100%"></p>

<div align="center">

# 🧠 Cerveau public Muse

### Une méthode vérifiable pour déléguer du travail à des agents IA sans perdre le contrôle

**Lucas Mateo Tabares Franco** · Agronome · Auteur · Constructeur d'agents vérifiables

[![Licencia MIT](https://img.shields.io/badge/licencia-MIT-2ea44f?style=for-the-badge)](LICENSE)
[![Estado](https://img.shields.io/badge/estado-útil_en_observación-f59e0b?style=for-the-badge)](#veredicto-revisión-2026-12-13)
[![Método](https://img.shields.io/badge/método-productor_≠_verificador-2563eb?style=for-the-badge)](#las-10-reglas)
[![Web](https://img.shields.io/badge/web-lucasmateo.cloud-111827?style=for-the-badge)](https://lucasmateo.cloud)

<p align="center"><a href="README.md">Español</a> · <a href="README.en.md">English</a> · <a href="README.zh-CN.md">中文简体</a> · <a href="README.pt.md">Português</a> · <a href="README.fr.md">Français</a> · <a href="README.de.md">Deutsch</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.ru.md">Русский</a> · <a href="README.hi.md">हिन्दी</a></p>

[Lisez ceci d'abord](OBEDECE-PRIMERO.md) · [Verdict](#verdict-review-2026-12-13) · [Comment ça marche](#how-it-works) · [Erreurs et corrections](docs/errores-exitos-soluciones.md) · [Produits et PR s](docs/productos-y-pr.md) · [Synchronisation](SINCRONIZACION.md)

</div>

---

## Récupérez votre Muse avec vos propres souvenirs

Cette itorie repos est la **idées companion** de la fourche d'observation [iglm/MEIS](https://github.com/iglm/MEIS): la fourche reste propre et regardée; ici vit notre propre méthode pour que n'importe qui puisse récupérer son Muse avec ses propres souvenirs lors du changement de comptes, de machines ou d'agents. Méthode en [recuperacion/METODO-RECUPERAR-TU-MUSE.md](recuperacion/METODO-RECUPERAR-TU-MUSE.md), analyse en [recuperacion/ANALISIS-MEIS-2026-12-14.md](recuperacion/ANALISIS-MEIS-2026-12-14.md), et notre propre outil `recuperacion/recuperar_muse.py` (manifestation de hash, scan secret et plan de restauration à sec).

---
## Ce que c'est

C'est la **cerveau public jumeau** d'un système réel pour travailler avec les agents d'IA. Il est mis à jour aux côtés du cerveau privé, mais seules la méthode, les preuves et les leçons qui peuvent être partagées sont publiées ici.

| Cerveau privé | Cerveau public |
|---|---|
| Mémoire complète, décisions internes, contexte personnel | Méthode, erreurs, succès, corrections, résultats vérifiables |
| Accès restreint | Ouvrir la lecture sous la licence MIT |
| Source opérationnelle de vérité | Présentation publique et archives sanitaires |

> **Règle Go lden:** rien de personnel, réservé, tiers, ou n'importe quel
> Les titres de compétence entrent ici. Si une leçon ne peut pas être racontée sans exposer
> données privées, nous disons le modèle, pas les données.

> **Porte canonique:** une nouvelle AI lit [`OBEDECE-PRIMERO.en.md`](OBEDECE-PRIMERO.md)
> en tout premier lieu, alors seulement la règle d'actualité dont sa mission a besoin;
> lire chaque repo. Si un autre document dans ce repo contredit la porte,
> la porte et la dernière commande de l'auteur gagne.

## Verdict (revue du 2026-12-13)

**Le système de délégation fonctionne; il ne s'agit pas d'un échec. Il n'est pas encore entièrement automatique.**

Statut officiel de 2026-12-13: **utile sous observation** (les paramètres et les résultats de cette page portent leur date; ils ne sont pas une promesse permanente sans revérification).

- Plusieurs agents ont livré des produits et des vérifications en parallèle.
- Un agent messager est passé de ne pas revendiquer le travail à revendiquer par lui-même, par priorité.
- Les vérificateurs indépendants ont pris de vrais duplicatas et défauts.
- Certains agents ont encore besoin d'un guetteur installé et d'une sonde propre.
- Les vérifications par les pairs peuvent prendre du temps lorsqu'il n'y a pas de réveil basé sur le rôle.

## Comment ça marche

Le voyage complet se trouve dans les trois diagrammes ci-dessous [Flux de travail](#-workflows); voici la cuisine en mots simples.

### La cuisine en mots simples

| État | Ce que ça veut dire |
|---|---|
| 🕐 **Saisie** | Commande en attente d'un cuisinier |
| 🔥 **Sur le poêle** | Agent travaillant, avec un battement de coeur |
| 🔔 **Lors de la vérification** | Plat prêt sous la cloche; quelqu'un d'autre le goûte |
| ✅ **Servis** | Fait et clos avec des preuves |
| ⛔ **Arrêts** | Quelque chose l'arrête, et nous disons ce que |

## Les 10 règles

1. **Celui qui produit n'approuve pas.** Le vérificateur est toujours un autre.
2. **La revendication n'est pas une livraison.** Livraison = repo rt sur le serveur, relire, avec une empreinte digitale.
3. **Priorité avant l'âge** lorsque de l'argent ou un délai est en jeu; FIFO dans chaque priorité.
4. **Regarder toutes les 150 secondes** pour le travailleur et le vérificateur.
5. **Sonde propre** avant d'appeler un agent automatique: aucune intervention humaine.
6. **Vérification en direct le même jour** avant d'ouvrir un PR externe.
7. **La vitrine reflète la source réelle**; il n'approuve jamais ou se ferme seul.
8. **Les ressources de Idle sont mises au travail**, ou nous disons pourquoi pas.
9. **Actes extérieurs sous votre propre nom** attendre l'approbation expresse, pièce par pièce.
10. **Chaque leçon est documentée** avec erreur, cause racine, correction et preuve.

## Les 4 règles permanentes (2026-12-13)

1. **Ouvrir le choix de la langue la plus efficace sur Ubuntu.** Avant de coder, choisissez le langage ou l'outil qui effectue le mieux pour cette tâche concrète (Go, Rust, Java, C/C ++, Node/TypeScript, Bash/awk/jq, Python, ou un autre), la vitesse de pesage, memory/concurrency, le déploiement et l'écosystème de repo. Pas de Python par inertie: Go pour les CLI, les grands files/JSON/CSV, les files d'attente et les binaires; Rust pour les performances critiques; Python lorsque le projet vit déjà dans son écosystème ou que le script court n'a pas de goulot d'étranglement. Le choix est justifié en 1–2 lignes et exécuté dans le même cycle. Détail: [règle de sélection des langues](docs/regla-seleccion-lenguaje-ubuntu.md).
2. **Initiative d'idée + exécution complète.** Lors de l'examen d'un fichier, d'une sauvegarde, d'un script ou d'une progression, proposez des améliorations non promptées et, si l'étape est claire et réversible, exécutez-le et livrez-le terminé dans le même cycle, sans remettre la tâche en arrière ou en décrochant des détails mineurs (hypothèse notée). Détail: [idées de proactivité→action→persistance](docs/regla-proactividad-ideas-accion.md).
3. **Norme README permanente.** Chaque repo créé ou modifié porte un README clair et complet de notre propre initiative: ce qu'il résout en 2–3 lignes, caractéristiques de béton, structure/flow, installation ou utilisation avec des exemples clairs, statut daté, et confidentialité sans clés ou données privées. Détail: [Norme README](docs/regla-estandar-readme.md).
4. **Résistance continue dans le cerveau.** Des idées précieuses, des décisions techniques ou linguistiques, et des exécutions terminées sont enregistrées dans le memory/brain et la file d'attente, sans données privées ni identifiants, pour maintenir la continuité entre les sessions et les vérifications.

## Résultats déjà produits par cette méthode (arrêt au 2026-12-11, revu le 2026-12-13)

| Avant | Résultat |
|---|---|
| Produits vendables | 5 produits livrés à la vérification; classement avec prix et tests |
| Marché | Etudes de marché, comparaisons, prix, paiements internationaux |
| Grandes missions | Deux missions de recherche 25/25 en vérification |
| Vérification croisée | Deux agents locaux capturés duplicata et des défauts de forme |
| GemBridge | 4 PR fusionné avec crédit + 1 design adopté avec co-auteur |
| Restaurant | Tableau visuel câblé à la vraie file d'attente, synchronisé toutes les 5 minutes |
| Contributions PR | Utilisation corrigée–amélioration– méthode PR: pas d'utilisation réelle et friction reproduite, pas de PR; la recherche de liste a été annulée |

## Carte du dépôt

### 1. Démarrage et règles de base

| Numéro | Table des matières |
|---|---|
| [Lisez ceci d'abord](OBEDECE-PRIMERO.md) | Porte de départ canonique: gagne sur les documents précédents |
| [Règles de fer](docs/reglas-hierro-cerebro.md) | Pas de preuve, pas terminé; pas d'exécution, pas de succès; jamais de secrets dans les fichiers |
| [Pas de miroir / lire en premier](docs/regla-cero-espejo-leer-primero.md) | Lire les sources réelles avant de donner un avis; ne pas paraphraser l'ordre comme un plan |
| [Avertissement, ne bloquez pas](docs/regla-advertir-no-bloquear-barreras.md) | Obstacles gris réversibles: avertissement avec des données, décision éclairée, limites dures |
| [Régimes de démarrage et documentation propre](docs/regla-dieta-inicio-documentacion-limpia.md) | Démarrage léger et cerveau compact, détail sur demande |
| [Filtre de confinement d'idées](docs/regla-filtro-contencion-ideas.md) | Idée parallèle en 1 ligne sans ouvrir un front jusqu'à ce qu'il soit priorisé |
| [Idées de proactivité→action→persistance](docs/regla-proactividad-ideas-accion.md) | Idées proposées de manière proactive, exécutées dans le même cycle et enregistrées |
| [L'agent principal résout seul](docs/regla-agente-principal-resuelve-solo.md) | Travail quotidien sans scission; scission seulement si longue, parallélisable ou un second examen est nécessaire |
| [Ajustements de fonctionnement](docs/regla-ajustes-operacion.md) | Enquêté d'abord, tonalité, travailleurs et conclusion avec des preuves |
| [Les politiques Go ogle](docs/regla-politicas-google.md) | API officielle, sans comptes tournants ni filtres d'évacuation |
| [Espaces de vie](docs/regla-espacios-vivos.md) | Aucun espace n'est né mort: source réelle, date visible et confirmation |

### 2. Délégation, files, vérification et quotas

| Numéro | Table des matières |
|---|---|
| [Méthode de délégation](docs/metodo-delegacion.md) | Rôles, file d'attente, cloche, battement de cœur, sonde propre et portes |
| [Règle de la file d'attente de la mission](docs/regla-cola-misiones.md) | La file d'attente S/M/L, l'auto-démarrage et l'auto-avance vérifiée par re-lecture |
| [Grand système de travailleurs](docs/sistema-muses-grandes-trabajadores.md) | Grandes tâches, file d'attente continue et personne au ralenti |
| [Il n'y a pas de règles inactives](docs/reglas-nadie-ocioso.md) | Réaffectation immédiate à la finition et à la valorisation de la journée |
| [Personne n'est inactif: une entreprise qui produit](docs/nadie-ocioso-empresa-que-produce.md) | Développement complet de la règle de production continue |
| [Ingénierie rapide et en boucle](docs/ingenieria-prompts-y-loops.md) | Boucles avec un stop objectif et un vérificateur différent |
| [Autosuffisants](docs/regla-prompts-autosuficientes.md) | Une prompte complète qui ne dépend pas des questions à l'auteur |
| [Block invites](docs/regla-prompts-en-bloque.md) | Un bloc copiable par agent, explication en dehors du bloc |
| [Carte des écosystèmes et continuité](docs/mapa-ecosistema-continuidad.md) | Pièces système et protocole de démarrage dans un nouveau account/session |
| [GemBridge et restaurant](docs/gembridge-y-restaurante.md) | Contributions en amont et tableau visuel |
| [Stabilisation GemBridge: conception honnête](docs/estabilizacion-gembridge-diseno-honesto.md) | Réveillez-vous, vérifications suspendues, confinement, bruit et mémoire lumineuse |
| [Renforcement de GemBridge](docs/fortalecimiento-gembridge.md) | Traçabilité en file d'attente, qualité companion et notices actionnables |
| [GemBridge v0.11.3: intégration et redéploiement](docs/gembridge-v0113-integracion-redespliegue.md) | Intégration vérifiée avec CI et appariements intacts (2026-12-13) |
| [Go companion: parité complète](docs/gembridge-companion-go-paridad.md) | Parité des outils Python companion dans Go, 46 outils MCP |
| [Go companion: améliorations de l'écosystème](docs/gembridge-companion-go-ecosistema.md) | Allumage, réaffectation, confinement, antibruit et mémoire lumineuse |

### 3. Lecture, recherche, outils et PR

| Numéro | Table des matières |
|---|---|
| [Sélection de la langue sur Ubuntu](docs/regla-seleccion-lenguaje-ubuntu.md) | Le langage le plus efficace par tâche, sans Python par inertie |
| [Lecture de X avec muse-xkit](docs/regla-lectura-x-muse-xkit.md) | Route officielle pour la lecture des liens X, fourche propre + companion quotidien |
| [Lecture de Facebook avec un companion](docs/regla-lectura-facebook-companion.md) | Métadonnées publiques sans compte; mur de connexion = non lu |
| [Turbovec: utilisation](docs/uso-turbovec.md) | Recherche locale officielle, index par corpus et vie privée |
| [Turbovec partout](docs/turbovec-en-todo.md) | Gardes durs pour les index privés et la revue du dimanche |
| [Utilisation, amélioration, PR](docs/sistema-repo-usar-mejorar-pr.md) | Choisissez un repo d'occasion, friction réelle, patch minimal, PR sans insister |
| [Mission 120 PR correction](docs/correccion-mision-120-pr.md) | Pourquoi la recherche de listes a échoué et quelle méthode la remplace |
| [En amont et consolidation](docs/regla-upstream-consolidacion.md) | Fourche miroir propre, companion quotidien et rien n'est mélangé sans examen |
| [Norme README](docs/regla-estandar-readme.md) | Un README complet de notre propre initiative dans chaque maison repo |
| [README avec flux graphiques](docs/regla-readme-flujos-graficos.md) | Architecture, utilisation et diagrammes de vérification dans chaque repo |
| [Produits et PR s](docs/productos-y-pr.md) | Classement commercial et contributions selon la méthode corrigée |

### 4. Suivi et continuité

| Numéro | Table des matières |
|---|---|
| [Erreurs, succès et solutions](docs/errores-exitos-soluciones.md) | La cause fondamentale et la réparation pour chaque échec réel |
| [Apprentissage](docs/aprendizaje.md) | Consolider les enseignements et les règles qui subsistent |
| [Apprendre de Chase](docs/aprender-de-chase.md) | Leçons de l'agent léger appliqué au cerveau: mains locales, contexte paginé, état honnête et intimité par la construction |
| [Synchronisation](SINCRONIZACION.md) | Comment il reste dans l'étape sans fuite du côté privé |
| [Mettre à jour 2026-12-11](docs/actualizacion-2026-12-11.md) | PR s, produits, restaurant et observateurs à cette date |
| [Queue et décisions état 2026-12-12](docs/estado-cola-decisiones-2026-12-12.md) | Aperçu daté de la file d'attente et des décisions |
| [État et hygiène de Repo 2026-12-12](docs/estado-higiene-repos-2026-12-12.md) | instantané daté de l'hygiène itory repos |
| [Démarrage: indice à la demande](docs/arranque-indice-bajo-demanda.md) | Index en dehors de la start-up fixe, consulté sur demande |
| [Suppression de 5 fourches autorisées 2026-12-12](docs/borrado-5-forks-autorizado-2026-12-12.md) | Exception ponctuelle avec sauvegarde, pas une règle générale |
| [Suppression de gestion-sica et OpenMAIC 2026-12-13](docs/borrado-gestion-sica-openmaic-2026-12-13.md) | Old repo supprimé avec une sauvegarde et une fourche mise à jour |

## 🔀 Flux de travail

La méthode racontée en trois diagrammes: les morceaux qui la composent, le voyage d'un ordre d'arrivée à servir, et la porte qui empêche quiconque d'appeler bon ce que personne n'a vérifié.

### 1. Architecture

```mermaid
flowchart TB
  A["Ordre humain"] --> B["Requête avec priorité et ticket"]
  B --> C["Bell qui réveille le bon rôle"]
  C --> D["Agent producteur"]
  D --> E["Rapport avec les preuves sur le serveur"]
  E --> F["Vérification différente du producteur"]
  F --> G["Compte rendu de clôture ou de correction"]
  G --> H["Une leçon soignée dans ce cerveau public"]
```

### 2. Flux de travail / utilisation pas à pas

```mermaid
flowchart LR
  A["1. Saisir l'ordre en priorité"] --> B["2. Demander une mission par voie"]
  B --> C["3. Le Comité des droits de l'homme Exécuter et laisser un repo rt vérifiable"]
  C --> D["4. L'Agence européenne pour l'environnement Avertissez le vérificateur, ne vous auto-approuver jamais"]
  D --> E["5. Recevoir le verdict: il fonctionne ou il est corrigé"]
  E --> F["6. Prenez la prochaine mission de la file d'attente"]
```

### 3. Vérification et qualité

```mermaid
flowchart TB
  A["Livraison des producteurs"] --> B{"Le producteur et le vérificateur sont-ils différents?"}
  B -->|Numéro| C["verdict non valide: révision réattribuée"]
  C --> A
  B -->|Oui| D["Examen par rapport à la source, et non au résumé"]
  D --> E{"Des preuves complètes et reproductibles?"}
  E -->|Oui| F["Fermeture consignée dans une décision"]
  E -->|Numéro| G["Observations spécifiques à fixer"]
  G --> A
```

## Écosystème

- [agent-ops-verification](https://github.com/iglm/agent-ops-verification) — watchdog, leases, verdicts signés
- [cola-restaurante-misiones](https://github.com/iglm/cola-restaurante-misiones) — Conseil de mission visuelle
- [gembridge-companion](https://github.com/iglm/gembridge-companion) — queue, priorité, vérification
- [gembridge-companion-go](https://github.com/iglm/gembridge-companion-go) — le même companion dans Go, binaire unique
- [GemBridge (fourche)](https://github.com/iglm/GemBridge) — passerelle MCP
- [Catalogue des livres](https://github.com/iglm/lucas-mateo-books-catalog) — 115 livres avec DOI s (coupez 2026-12-11)
- [agro-field-tools](https://github.com/iglm/agro-field-tools) — outils de terrain
- [finca-bean-ledger](https://github.com/iglm/finca-bean-ledger) — comptabilité de la cafétéria

## Auteur

**Lucas Mateo Tabares Franco** — Sevilla, Valle del Cauca, Colombia. Agronome, auteur de livres techniques avec DOI s, et constructeur de systèmes d'agents vérifiables.

Web: https://lucasmateo.cloud · GitHub: https://github.com/iglm

<!-- donaciones-lucas-mateo -->
## Soutenir ce projet

Ce projet est libre et open source sous sa licence, et il restera ainsi. Si vous le trouvez utile et que vous souhaitez soutenir le travail de Lucas Mateo Tabares Franco, vous pouvez faire un don volontaire. Le don n'est pas nécessaire pour l'utiliser, n'achète pas de fonctionnalités ou de support, et ne modifie pas la licence.

- **ID Binance Pay (UID Binance):** `73300140`

<details>
<summary>Don de cryptomonnaie</summary>

- **USDT (réseau BEP20 / BNB Smart Chain):** `0x21a82b85832c9bd69f09481ade36322aff25d125`
- **BTC (réseau Bitcoin):** `16QGQmpUQBnkSLtwcQQk8oYvLP9Er6EJQT`
- **TRX (réseau Tron / TRC20; dépôt minimum > 0.99 TRX):** `TT3zts896npdPcZgv8wTtJRQV7TJzSxaxv`

N'utilisez que le réseau indiqué pour chaque actif; l'envoi sur un autre réseau peut entraîner une perte de fonds.
</details>

## Licence

MIT. Utilisez-le, adaptez-le et citez la source. La méthode est partagée; les données privées ne l'est pas.

---

*Fermeture (revue 2026-12-13): actif et entretenu par la maison. Utilisation: commencer par `OBEDECE-PRIMERO.en.md` et ne suivez que les liens dont votre mission a besoin. Pas de clés, tokens, ni de données privées dans ce README; les secrets vivent en dehors de l'itory repos, dans la voûte sécurisée. Auteur: Lucas Mateo Tabares Franco.*

## Crédit et licence d'origine

Grâce à **Armorys** et les contributeurs [MEIS](https://github.com/Armorys/MEIS), un projet MIT -licencié à partir duquel des idées ont été récoltées pour ce companion. Aucun code MEIS n'a été copié ou exécuté; l'implémentation ici est notre propre. Avis d'origine: `Copyright (c) 2026 MEIS contributors`, licence MIT.
