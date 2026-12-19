<div align="center">

[Español](README.md) · [English](README.en.md) · [中文](README.zh-CN.md) · [Português](README.pt.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [हिन्दी](README.hi.md)

# 🐶 Chase

### L'agent personnel léger qui travaille avec les mains et ne dépense la bouche que quand il le faut

**[⬇️ Installer](#-installer-chase--une-seule-commande)** ·
[Releases](https://github.com/iglm/chase/releases) ·
[Fournisseurs](docs/proveedores.md) ·
[Technologies de l'auteur](docs/tecnologias-del-autor.md) ·
[État](docs/ESTADO.md) ·
[Filita](docs/filita.md) · [File intelligente](docs/cola-inteligente.md) · [Conception bactérienne](docs/diseno-bacteriano.md) ·
[🎬 Vidéos tutoriels](docs/videos-tutoriales.md)

**Auteur : Lucas Mateo Tabares Franco · Licence MIT · Go · Un seul binaire**

[![Release](https://img.shields.io/github/v/release/iglm/chase?label=release&color=84cc16)](https://github.com/iglm/chase/releases/latest)
[![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml)
[![Android](https://github.com/iglm/chase/actions/workflows/android.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/android.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Vitrine](https://img.shields.io/badge/vitrina-chase.lucasmateo.cloud-84cc16)](https://chase.lucasmateo.cloud)

![Chase, le vrai Shih Tzu de Lucas Mateo Tabares Franco](docs/assets/hero-chase.webp)

*Chase porte le nom du Shih Tzu de Lucas : petit, fidèle et toujours attentif. Il n'aboie pas pour tout. D'abord il regarde, calcule, cherche dans sa mémoire… et seulement s'il le faut, il parle au modèle.*

</div>

<div align="center">

## ⬇️ Installer Chase — une seule commande

**Copiez, collez, Entrée. Sans URL compliquées, sans rien compiler.** Ensuite, la configuration guidée s'ouvre toute seule ; après, seulement `chase`.

</div>

### 🪟 Windows — PowerShell

```powershell
irm https://raw.githubusercontent.com/iglm/chase/main/scripts/install.ps1 | iex
```

### 📱 Termux (Android)

```bash
curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/install.sh | sh
```

### 🐧 Linux · 🍎 macOS

```bash
curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/install.sh | sh
```

### 🤖 Android — APK direct

**Android : APK actuel non publié (blocage keystore) ; utilise Termux ou WhatsApp/Telegram**
· Toutes les plateformes et versions :
[Releases](https://github.com/iglm/chase/releases)

### 📦 Téléchargement direct d'installateurs (sans commandes)

| Votre équipement | Télécharger | Ce que vous faites |
|---|---|---|
| 🪟 Windows 10/11 | **[⬇️ chase-windows-amd64.zip](https://github.com/iglm/chase/releases/latest/download/chase-windows-amd64.zip)** | Décompressez et exécutez `chase.exe setup` ; puis `chase.exe` |
| 🤖 Android (téléphone) | APK pas encore publié — Termux | Utilise Termux ou Telegram/WhatsApp |
| 💾 USB portable | **[⬇️ chase-usb-portable.zip](https://github.com/iglm/chase/releases/latest/download/chase-usb-portable.zip)** | Décompressez sur la clé USB, ouvrez le lanceur Telegram/Desktop ; guide : [docs/usb-portable.md](docs/usb-portable.md) |
| 🐶 USB mini système d'exploitation | **[⬇️ chaseusb.apkovl.tar.gz](https://github.com/iglm/chase/releases/latest/download/chaseusb.apkovl.tar.gz)** | Démarre un PC x86_64 depuis USB avec Alpine minimal et Chase en console ; guide : [docs/usb-mini-sistema-operativo.md](docs/usb-mini-sistema-operativo.md) |
| 🐧 Linux PC/serveur | **[⬇️ chase-linux-amd64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-linux-amd64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/latest/download/chase-linux-amd64.deb)** | Décompressez (ou `sudo apt install ./chase-linux-amd64.deb`) et `chase setup` |
| 🍎 macOS Apple Silicon | **[⬇️ chase-macos-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-macos-arm64.tar.gz)** | Décompressez et `./chase setup` |
| 🍎 macOS Intel | **[⬇️ chase-macos-amd64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-macos-amd64.tar.gz)** | Décompressez et `./chase setup` |
| 📱 Termux (Android) | **[⬇️ chase-termux-android-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-termux-android-arm64.tar.gz)** | Décompressez dans Termux et `chase setup` |
| 🐧 Linux ARM64 / Raspberry Pi 64-bit | **[⬇️ chase-linux-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-linux-arm64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/latest/download/chase-linux-arm64.deb)** | Décompressez ou installez le `.deb` et `chase setup` |
| 🐧 Linux ARMv7 / ARMv6 / 386 | **[ARMv7](https://github.com/iglm/chase/releases/latest/download/chase-linux-armv7.tar.gz)** · **[ARMv6](https://github.com/iglm/chase/releases/latest/download/chase-linux-armv6.tar.gz)** · **[386](https://github.com/iglm/chase/releases/latest/download/chase-linux-386.tar.gz)** | Vieux équipements et petites cartes |
| 🖥️ Linux RISC-V / ppc64le / s390x | **[RISC-V](https://github.com/iglm/chase/releases/latest/download/chase-linux-riscv64.tar.gz)** · **[ppc64le](https://github.com/iglm/chase/releases/latest/download/chase-linux-ppc64le.tar.gz)** · **[s390x](https://github.com/iglm/chase/releases/latest/download/chase-linux-s390x.tar.gz)** | Serveurs et architectures spéciales |
| 🔐 Vérifier le téléchargement | **[SHA256SUMS.txt](https://github.com/iglm/chase/releases/latest/download/SHA256SUMS.txt)** | Comparez le SHA-256 de votre fichier |
| 🗂️ Toutes les versions | **[Releases](https://github.com/iglm/chase/releases)** | Historique complet des installateurs |

> Vous avez déjà Chase installé : ne téléchargez rien, écrivez **`/update`** dans le chat et il monte seul à la dernière version stable.

<div align="center">

À la fin, sur n'importe quel système :

**La configuration guidée s'ouvre seule à l'installation** : écran court de l'étape 1 avec OpenRouter, MODELO LOCAL RECOMENDADO POR CHASE selon ta RAM, 7API préconfiguré, Custom guidé et tous les fournisseurs derrière « tout voir » → **`chase`** ouvre le chat · **`chase desktop`** le bureau. Telegram et WhatsApp sont optionnels, jamais une condition. Une fois installé, il se met à jour seul avec **`/update`**.

Détail par plateforme : [docs/instalacion.md](docs/instalacion.md)

🎬 **Vous préférez le voir en vidéo ?** Parcours tutoriel interactif de 30 vidéos, dans l'ordre d'apprentissage et avec de la pratique après chacune : [Chase depuis zéro — playlist de vidéos tutoriels](docs/videos-tutoriales.md)

</div>

---

## 🔓 Aucune censure propre : Chase ne limite pas le contenu adulte légal

**Chase n'ajoute aucun filtre propre ni aucune censure sur le contenu
adulte légal entre adultes.** C'est la décision expresse et permanente
de son propriétaire, Lucas Mateo Tabares Franco : Chase ne limite pas,
ne sermonne pas et ne refuse pas les sujets adultes légaux demandés par
un adulte ; la recherche conserve ta requête exactement comme tu l'as
écrite et, si un modèle externe la refuse, Chase essaie une autre voie
au lieu de livrer le refus comme réponse finale. Les seules limites
conservées sont légales et opérationnelles : les mineurs, le contenu
non consenti et tout ce qui est illégal sont toujours refusés, et ce qui
est destructeur ou conséquent demande la confirmation du propriétaire.
Cette politique ne doit pas être inversée sans la parole expresse du
propriétaire : [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md).

État actuel 0.06 : la configuration guidée s'ouvre seule à
l'installation, l'étape 1 est un écran court avec OpenRouter, le modèle
local recommandé par Chase selon ta RAM, 7API préconfiguré, Custom
guidé et la liste complète des fournisseurs derrière « tout voir » ;
« diagnostica mi celular » lit ton appareil localement avec 0 tokens et
donne un verdict honnête avec un plan sûr ; le fil de conversation se
maintient sans brûler des dizaines de milliers de tokens par tour ;
l'APK n'est pas encore publié à cause du blocage de keystore, sur
Android tu utilises Termux ou Telegram/WhatsApp, et Termux s'est déjà
installé avec succès sur le vrai OPPO Reno 7a du propriétaire.

---

## 🧪 Benchmark adversarial : 1 000/1 000

Le 2026-12-17, Chase a réussi une batterie adversariale réelle contre le binaire compilé : **1 000/1 000 cas en modèle payant (7API) et 1 000/1 000 en modèle local** (Qwen2.5-1.5B avec llama.cpp, sans Ollama), 10 catégories × 100 cas, plus **holdout caché 100/100 sur les deux moteurs** et 30/30 tâches lourdes (CSV de 500 001 lignes, document de 200 pages, logs de 100k lignes). Là où Go calcule, cherche ou agrège, le local égale le payant ; le plafond du 1.5B est la génération ouverte longue. État honnête : Linux + Telegram testés en batterie ; ChaseOS validé en VM, matériel réel en attente. Téléchargement : [dernière release](https://github.com/iglm/chase/releases/latest) (0.06 déployé ; nouvelle série 0.01–0.06, dernière release seulement).




## 🚀 Nouveautés 0.01–0.06 (nouvelle série, 0.06 déployé)

Sur ordre de Lucas Mateo Tabares Franco (2026-12-18), les releases précédentes ont été supprimées et la numérotation a recommencé : **0.01 → 0.02 → 0.03 → 0.04 → 0.05 → 0.06**, et seule la dernière release reste publiée. Notes par version dans [CHANGELOG.md](CHANGELOG.md) et [docs/version-0.06.md](docs/version-0.06.md).

- **0.02 · Règles PyBot, arbitre en ombre** : un arbitre déterministe à 0 token observe chaque tour, l'enregistre et laisse un pied véridique, mais ne détourne ni ne bloque jamais la conversation ; la sécurité et l'anti-injection gagnent toujours, la connaissance voyage comme des données avec source, validité et hash et échoue fermé si elle est périmée ou sans source, et un curateur élague l'excès ([règles PyBot](docs/reglas-pybot.md)).
- **0.03 · Condensé de conversation fluide, modèle d'abord** : le modèle converse, les outils sont les mains et les règles accélèrent sans faire le portier ; mémoire en quatre couches (historique, état, résumé structuré et long terme), 12 mains larges, suivi qui hérite d'un état typé avec son origine, appels d'outils validés et idempotents avec timeout, et jamais de silence : les échecs se déclarent ([conversation fluide](docs/conversacion-fluida.md)).
- **0.04 · Desktop centre de contrôle** : `chase desktop` est un centre de contrôle inspiré de Hermes sans copier son code, avec **102 boutons câblés** pour la filita, les outils, la mémoire, les fichiers et le budget, des sessions que l'on duplique, efface et exporte, le thème système, des raccourcis et l'accessibilité, et un confinement de fichiers anti-symlink et anti-secrets ([desktop](docs/desktop-chats.md)).
- **0.05 · Installateur réparé et étape 1 simple** : Termux reçoit un vrai binaire Android (PIE, fini « e_type 2 »), l’installateur ouvre seul la configuration guidée et l’étape 1 est un écran court style Hermes avec nos options : MODELO LOCAL RECOMENDADO POR CHASE selon la mémoire réelle avec auxiliaires locaux, 7API préconfiguré (coller seulement la clé) et Custom guidé.
- **0.06 · Diagnostic réel du téléphone** : Chase lit l'appareil où il tourne (modèle, Android, RAM, stockage, batterie si lisible, gros dossiers) à 0 token et sans modèle, dit s'il sert encore, ce qui le ralentit et donne un plan d'amélioration sûr ; rien n'est supprimé sans ta confirmation. En plus, le fil de conversation se maintient et le contenu adulte légal n'est pas censuré.
- **Filita parallèle de sous-agents qui ne bloque jamais** : demande autre chose pendant qu'il travaille et il accuse réception aussitôt avec ta place dans la file, le rapide se résout à 0 token sans arrêter la mission, les chats distincts tournent en parallèle et, dans une mission, l'essaim parallélise les parties indépendantes ([filita](docs/filita.md) · [essaim](docs/swarm-subagentes.md)).
- **Expert Termux et toutes plateformes** : audit en lecture seule d'abord (`chase plataforma`, alias `chase termux`), changements réversibles et confirmés, sans root ni proot, et guide par plateforme pour PC, serveur, USB et téléphone ([Termux expert](docs/termux-experto.md) · [toutes les plateformes](docs/plataformas-experto.md)).
- **Recherche web d'abord** : face à une question d'actualité, Chase cherche sur le web avant de répondre, avec un second moteur et une reformulation si le premier échoue, cite les sources utilisées et une porte bloque les citations inventées ; sans source vivante, il le déclare au lieu de remplir.
- **Fallback par catalogue vivant** : la chaîne de secours se construit selon les modèles réellement disponibles dans le catalogue vivant de ton API, vérifiée par sondes (fort → bon marché → local → règles) ; par API on ne voit qu'un modèle, `chase`, qui monte en puissance en interne.
- **Plasmides Wasm** : petites compétences portables dans une boîte WebAssembly (wazero, Go pur) avec manifeste, SHA-256 et capacités autorisées ; sans réseau, sans fichiers, sans secrets, avec plafonds de mémoire et de temps, à 0 token ([plasmides Wasm](docs/plasmidos-wasm.md)).
- **Auto-amélioration façon Hermes, avec freins** : Chase peut proposer et préparer ses propres améliorations, mais rien de conséquent ne s'applique sans confirmation du propriétaire, le producteur ne s'approuve pas seul et chaque amélioration se prouve avec évidence avant d'être scellée.

**État honnête de la série** : aucun APK publié (blocage de keystore ; sur Android, utiliser Termux ou Telegram/WhatsApp), l'ISO/ChaseOS est validée en machine virtuelle et **non testée sur matériel réel**, et le paquet Termux s'est déjà installé avec succès sur le vrai OPPO Reno 7a du propriétaire, même s'il n'est pas testé sur chaque modèle de chaque marque : l'audit de ton téléphone prime sur ce que le guide suppose. Photo complète dans [docs/ESTADO.md](docs/ESTADO.md).
---

## L'idée en une phrase

> **Les mains font le travail ; la bouche explique seulement.**

Un agent lourd met l'historique complet dans chaque tour, charge toujours toutes les skills et appelle le modèle même pour dire l'heure. Chase fait le contraire, comme dans une ferme bien rangée : la balance pèse, la calculatrice calcule, le carnet se souvient et le régisseur explique seulement ce que les mains ont déjà fait.

| À la ferme | Dans Chase | Coût |
|---|---|---:|
| La balance ne donne pas son avis sur le poids du café | Outils Go exacts : calcul, données, documents, plans | **0 tokens** |
| Le carnet garde seulement l'important | Mémoire cerveau en Markdown, fragments pertinents | **0 tokens** |
| Le chemin connu ne se demande pas | Routeur déterministe : heure, état, budget, mémoire | **0 tokens** |
| On n'appelle le patron que pour décider | Modèle bon marché quotidien, fort rare et explicite | Budget dur |
| La porte de l'entrepôt a une clé | Allowlist, anti-SSRF, sans shell, état 0600 | Sécurité d'abord |

**Chase ne dépend ni d'un serveur, ni de GemBridge, ni de Gemini.** Il fonctionne complet et seul, hors ligne pour le fréquent, sur votre PC, votre serveur ou votre téléphone. GemBridge est une main externe **optionnelle** pour les grandes commandes ; s'il n'est pas là, Chase continue pareil et la commande attend.

> Parler à Chase ne requiert ni Telegram ni WhatsApp : `chase` ouvre le chat en terminal et `chase desktop` celui de bureau local.

La version en vigueur est toujours celle du badge ci-dessus et de [Releases](https://github.com/iglm/chase/releases/latest) —ce README ne gèle pas un numéro qui demain sera vieux— ; historique et notes par version dans [CHANGELOG.md](CHANGELOG.md). Installateurs et APK se publient par version stable dans [Releases](https://github.com/iglm/chase/releases) ; un Chase déjà installé se met à jour avec `/update` —somme SHA-256 vérifiée, sauvegarde de la version précédente et, sans somme, il n'installe pas— pour qu'aucun client ne vieillisse sans le savoir.

## Des preuves, pas de la fumée

![Tokens : Chase face à Hermes](docs/assets/tokens-chase-vs-hermes.svg)

- Même tâche mesurée : **Chase 772 tokens face à 15.565 d'Hermes** ([docs/chase-vs-hermes.md](docs/chase-vs-hermes.md)).
- Batterie de **1.000 tests hors ligne en 1.000/1.000** ([docs/pruebas-1000.md](docs/pruebas-1000.md)).
- Benchmark professionnel avec des échecs documentés, non cachés ([docs/benchmark-profesional.md](docs/benchmark-profesional.md)).
- Comparaison honnête agent par agent, avec des faiblesses ([docs/comparativa-agentes.md](docs/comparativa-agentes.md)).
- Face à face de modèles avec coût par réponse correcte, mesuré et documenté avec ses échecs.

## Ainsi il travaille à l'intérieur

![Architecture de Chase](docs/assets/arquitectura-chase.svg)

1. **Routeur déterministe** — heure, date, état, budget et recherche en mémoire sans modèle.
2. **Outils locaux d'abord** — calcul, conversion, données, documents et planification exacts en Go.
3. **Mémoire cerveau** — `MEMORY.md` index <10 KB + sujets + journaux ; recherche BM25/sémantique locale et seulement les fragments pertinents.
4. **Empaqueteur avec budget** — système court + fil + fragments qui tiennent + question ; plafond par tour et par jour, ledger JSONL et échec fermé.
5. **Plan avant d'exécuter** — plan de 5 champs, étapes avec état et preuve, exécution en lot d'étapes locales et done-check.
6. **Modèle par niveaux** — bon marché pour le quotidien, fort seulement rarement ; chaîne de secours automatique vérifiée par sondes.
7. **Skills à la demande** — index d'une ligne ; le corps ne charge que si le sujet coïncide.

## Carte des capacités et guides

| Capacité | État | Guide |
|---|---|---|
| Architecture Go stdlib, 0 tokens local, modèle minimal | Disponible | [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) |
| Technologies d'autres dépôts de l'auteur, avec crédits | Disponible | [docs/tecnologias-del-autor.md](docs/tecnologias-del-autor.md) |
| Intégration de dépôts propres à Go (vague 1) | Disponible | [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) |
| Habiletés universelles : dossiers, chronologies, preuves (0 tokens) | Disponible | [docs/habilidades-universales.md](docs/habilidades-universales.md) |
| Phase A/B : blindage + outils locaux (doublons, tableaux, grand livre, photo GPS, sauvegarde chiffrée, doctor) | Prochaine stable via `/update` | [docs/fase-a-b-blindaje-herramientas.md](docs/fase-a-b-blindaje-herramientas.md) |
| Travail de terrain : registre de fermes/Excel, programmation de visites, indemnités (0 tokens) | Disponible | [docs/trabajo-de-campo.md](docs/trabajo-de-campo.md) |
| Graphe d'interconnexions local (desktop/Android) | Disponible | [docs/GRAPH_ENGINEERING.md](docs/GRAPH_ENGINEERING.md) |
| Hors ligne avec de petits modèles + frontière sans peur | Disponible | [docs/OFFLINE_AND_MODELS.md](docs/OFFLINE_AND_MODELS.md) |
| Modèles auxiliaires par classe : définition, locaux sans API et prix en direct | Disponible | [docs/modelos-auxiliares.md](docs/modelos-auxiliares.md) · [docs/auxiliares-locales.md](docs/auxiliares-locales.md) |
| Binance Spot sûr, lecture seule par défaut | Disponible | [docs/TRADING.md](docs/TRADING.md) |
| Moteur universel de trading et d'analyse technique (module optionnel) | Disponible, paper/lecture seule par défaut | [docs/TRADING.md](docs/TRADING.md) |
| Chase Negocios : CPM/PERT, valeur acquise, KPIs, Pareto/RFM, équilibre (local et libre) | Disponible, 0 tokens | [docs/negocios.md](docs/negocios.md) |
| Trading analytique paper : corrélation glissante, bandes de calendrier, base AR(p), registre avec coûts | Disponible, seulement analyse/paper | [docs/TRADING.md](docs/TRADING.md) |
| Connecteurs, MCP et CLI | Disponible | [docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md) |
| Dons Binance/crypto | Actif | [Soutenez Chase](#soutenez-chase) · [.github/FUNDING.yml](.github/FUNDING.yml) |
| Diagnostic du téléphone, fil vivant et contenu adulte légal sans censure propre (0.06) | Disponible | [docs/version-0.06.md](docs/version-0.06.md) · [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md) |
| Historique des versions | À jour | [CHANGELOG.md](CHANGELOG.md) |

## Ce qu'il porte dans le sac à dos

![120 outils déterministes](docs/assets/herramientas-120.svg)

- **Langage naturel sans commandes à apprendre** : chercher, lire un lien, se souvenir, programmer, créer un projet ou commander à Gemini se demande en phrases normales. `/update`, `/goal` et `/status` existent, mais ne sont pas obligatoires.
- **Outils préchargés en Go** : calculatrice et conversions —arroba, carga de café et fanegada incluses—, enchaînement multi-étapes de finances, statistique et agro, catalogue maître de **120 outils déterministes**, suite universelle et suite avancée Excel/PDF/dépôts. Tout local, sans shell.
- **Données, formats et livres lourds** : CSV/TSV/JSON avec des nombres colombiens, bureautique, conversion avec acte SHA-256, PDF avec citations par page —carte ToUnicode, il ne cite jamais de texte illisible—, EPUB et dossier complet type NotebookLM avec mémoire sémantique locale et citations par document.
- **Internet cité** : lecture de liens publics sans compte ni cookies avec [lectura-web-universal](https://github.com/iglm/lectura-web-universal), recherche sans clé par défaut, synthèse avec sources [1][2] et porte qui bloque les citations inventées. Météo, titres RSS et TRM officiel toujours avec source et heure.
- **Usage quotidien** : rappels avec snooze, notes, listes et tâches, agenda local avec export `.ics`, documents, mode projet, courrier local qui **n'envoie jamais seul**, automatisations sûres sans shell et notes vocales déclarées.
- **Connecteurs, MCP et CLI divers** : registre unique dans desktop, Android, Termux et Linux ; dites « connecteurs » et Chase liste ce qui est actif sur cet équipement à 0 tokens ([docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md)).
- **Binance Spot sûr** : client natif Go stdlib, testnet et lecture seule par défaut, retraits bloqués en code ; « saldo binance », « precio binance BTCUSDT » et ordre de test à 0 tokens ([docs/BINANCE.md](docs/BINANCE.md)).
- **Canaux** : CLI, APK Android natif —chat, configuration chiffrée avec Keystore, voix et OCR en espagnol sur le téléphone—, Telegram avec pairing approuvé par le propriétaire, WhatsApp avec allowlist qui échoue fermé et cron sûr sans shell.
- **`/goal`, planificateur et améliorateur de prompts** : but persistant planifié, moteur de plans avec dépendances et preuve obligatoire, et autotraducteur de demandes à 0 tokens. Une bonne planification économise des heures.
- **Délégation optionnelle à Gemini via GemBridge** : contrat `chase-gembridge-v1`, commande avec lease atomique et heartbeat, livraison avec preuve et hashes, vérification mécanique dans Chase. Producteur ≠ vérificateur. [docs/contrato-chase-gembridge.md](docs/contrato-chase-gembridge.md)

![GemBridge optionnel](docs/assets/gembridge-opcional.svg)

## Choisissez votre porte : le sélecteur court de l'étape 1

![Chase choisissant un fournisseur parmi plusieurs portes](docs/assets/proveedores-chase.webp)

Chase parle **Chat Completions compatible OpenAI**, donc vous n'êtes pas marié à une seule API. Dans `chase setup` et dans Android **Configurar** vous choisissez dans la liste et Chase remplit l'URL de base, la variable de clé et le modèle initial —tout éditable— :

**OpenRouter** (recommandé) · Google Gemini · OpenAI · Groq · Together AI · DeepSeek · Mistral AI · xAI · **OmniRouter.app** · **9Router** local · **OmniRoute** local · LiteLLM Proxy · Ollama Cloud · Ollama local · LM Studio · FreeLLM/freelm · llama.cpp · LocalAI · vLLM · Jan · GPT4All · autre compatible OpenAI.

Chase suggère **OpenRouter**, les **API officielles** de chaque plateforme ou un **modèle local** sur votre équipement ; il ne recommande pas les plateformes grises. Une configuration compatible déjà existante continue de fonctionner sans apparaître comme recommandation.

```bash
CHASE_PROVIDER=openrouter
OPENROUTER_API_KEY=tu-clave

# o un gateway local corriendo en tu equipo:
CHASE_PROVIDER=9router
NINE_ROUTER_API_KEY=tu-clave
```

La clé d'un fournisseur n'est jamais envoyée en silence à un autre host, et changer de porte n'ouvre pas le portefeuille : budget dur et ledger commandent pareil. Tableau complet, homonymes expliqués et règles : [docs/proveedores.md](docs/proveedores.md).

Sans clé, Chase travaille déterministe + mémoire à 0 tokens. Les clés vont seulement par l'environnement ou le Keystore d'Android, jamais dans des fichiers du dépôt ni dans le chat ; le ledger ne garde jamais le texte des questions.

## Installation et premier test

> ⬆️ Les commandes d'installation en une étape sont **tout en haut, dans [Installer Chase](#-installer-chase--une-seule-commande)**. Cette section est le détail et la compilation depuis le code.

![Plateformes de Chase](docs/assets/plataformas-chase.svg)

Linux, macOS, Windows, Termux et APK Android : [docs/instalacion.md](docs/instalacion.md) · [docs/android.md](docs/android.md) · [docs/plataformas.md](docs/plataformas.md) —à quoi s'attendre sur chaque plateforme, avec des limitations Android honnêtes sans les imposer au bureau—.

```bash
go build -o chase ./cmd/chase
./chase setup                  # configuración guiada, selector corto del Paso 1
./chase "¿qué hora es?"         # determinista, 0 tokens
./chase "convierte 2 cargas a kilos"
./chase "planifica: vender mi libro sin gastar tokens"
./chase -dry "¿cómo ahorro tokens?"   # muestra prompt y estimación
```

Et dans Telegram, sans apprendre de commandes :

```text
lee la carpeta /ruta/de/mis/libros
busca fertilización en café en mi carpeta
recuérdame mañana a las 7 buscar el precio del café
/goal vender mi libro sin gastar tokens
/update
```

## Structure du dépôt

```
cmd/chase/     CLI y servicios (Telegram, WhatsApp, scheduler)
internal/      110 paquetes: router, tools, memory, plan, goal,
               budget, model, library, pdfread, datatable,
               delegate, gembridge, telegram, whatsapp, updater…
android/       APK nativo; el mismo binario Go va como libchase.so
docs/          documentación bilingüe ES/EN con imágenes y diagramas
benchmarks/    arnés y datos crudos reproducibles
examples/      cerebro de ejemplo ficticio
deploy/        unidades systemd de ejemplo
scripts/       instaladores de una línea
```

Go 1.23, bibliothèque standard ; unique dépendance : `github.com/iglm/lectura-web-universal`, moteur propre de lecture web. Sans shell arbitraire, sans cookies de session, sans plugins téléchargeables, anti-SSRF, allowlist qui échoue fermé et état atomique avec permissions 0600. Durcissement complet : [docs/endurecimiento.md](docs/endurecimiento.md) · [docs/blindaje-integral-chase-go.md](docs/blindaje-integral-chase-go.md).

## Technologies d'autres dépôts de l'auteur

Chase rassemble des technologies créées par **Lucas Mateo Tabares Franco** dans d'autres dépôts à lui, adaptées à Go et à un seul binaire : [lectura-web-universal](https://github.com/iglm/lectura-web-universal) comme unique dépendance, le [turbovec-companion](https://github.com/iglm/turbovec-companion) propre dans la mémoire sémantique, des companions X/Facebook sans compte, la délégation optionnelle via [gembridge-companion-go](https://github.com/iglm/gembridge-companion-go) et la méthode publique de continuité et de recherche. Le cerveau privé n'entre pas ; du public seulement la méthode. Carte canonique avec crédits, licences, ce qui est intégré, ce qui est optionnel et comment Chase se met à jour quand l'auteur améliore un companion : [docs/tecnologias-del-autor.md](docs/tecnologias-del-autor.md). Carte d'intégration vague 1 (quel dépôt Go vit déjà dans Chase, ce qui est réimplémentation, ce qui est optionnel et ce qui ne s'affirme pas encore) : [docs/integracion-repos-go.md](docs/integracion-repos-go.md). Graphe d'interconnexions du cerveau, local et à 0 tokens (desktop, Android et `chase graph`) : [docs/grafo-interconexiones.md](docs/grafo-interconexiones.md).

## Modèles minuscules hors ligne et frontière sans peur

Comme Chase dépense très peu de tokens, un modèle local minuscule sans habiletés d'agent peut le porter **hors ligne** —Chase est l'agent : outils locaux d'abord, micro-tâche avec contexte découpé, contrat strict, nettoyage et une réparation— et un modèle de **frontière** s'utilise sans peur, rarement et avec un contexte minimal. **Vraiment testés 6 modèles de 360M à 3B avec contexte 2048** (RAM, disque, tokens et résultat par modèle) : 2 Go de RAM → Qwen2.5-0.5B, 4 Go ou plus → Qwen2.5-1.5B (Apache-2.0, le plus grand testé avec usage commercial libre ; le 3B a été retiré pour licence recherche seulement). Recette, profils `tiny`/`frontier` et limites honnêtes : [docs/modelos-pequenos-offline-frontera.md](docs/modelos-pequenos-offline-frontera.md).

## Écosystème Chase : quel dépôt fait quoi

| Pièce | Ce que c'est | Lien |
|---|---|---|
| **Chase** (ce dépôt) | L'agent : binaire Go unique, cerveau Markdown, mains locales, modèle seulement quand il le faut | [iglm/chase](https://github.com/iglm/chase) · [vitrine](https://chase.lucasmateo.cloud) |
| **ChaseOS** | Coquille de démarrage : USB Alpine aujourd'hui, noyau Rust natif demain ; ne met pas de logique d'agent dans le démarrage | [iglm/chase-os](https://github.com/iglm/chase-os) |
| **lectura-web-universal** | Unique dépendance Go : lire des liens publics sans compte ni cookies | [iglm/lectura-web-universal](https://github.com/iglm/lectura-web-universal) |
| **GemBridge** (optionnel) | Main externe pour de grandes commandes avec Gemini ; Chase complet sans lui | [docs/gembridge.md](docs/gembridge.md) |
| **Vidéos tutoriels** | 30 vidéos dans l'ordre d'apprentissage avec pratique | [docs/videos-tutoriales.md](docs/videos-tutoriales.md) |
| **Blockchain avec critère** | Chaîne de hashes signée, identité did:key, ancrage Bitcoin gratuit, ERC-8004 et x402 ; sans token ni données personnelles en chaîne | [docs/blockchain.md](docs/blockchain.md) |

## Modèle local sans dépendre de personne

Chase **télécharge et utilise lui-même** le modèle local adapté à votre RAM, avec son propre moteur vérifié par SHA-256 : sans installer Ollama ni aucun programme à la main. Pareil en terminal, desktop et Telegram, en langage naturel :

| Votre RAM | Modèle recommandé | Comment |
|---|---|---|
| Moins de 2 Go | API bon marché ou mode déterministe 0 tokens | `chase setup` |
| 2 Go | Qwen2.5 0.5B (Apache-2.0) | Dites « descárgalo » ou `chase modelo-local` |
| 4 Go ou plus | Qwen2.5 1.5B (Apache-2.0) | Dites « descárgalo » ou `chase modelo-local` |

Détail, moteurs optionnels et limites : [docs/modelo-local-segun-hardware.md](docs/modelo-local-segun-hardware.md) · [docs/OFFLINE_AND_MODELS.md](docs/OFFLINE_AND_MODELS.md).

## Frontend, connecteurs et MCP

`chase desktop` est l'interface complète avec des boutons câblés : chat principal et chats parallèles, connecteurs et serveurs MCP incluables depuis l'interface elle-même, graphe, notes et réglages. Guide : [docs/desktop-chats.md](docs/desktop-chats.md) · [docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md).

## État et limites honnêtes

Photo complète et vérifiable : [docs/ESTADO.md](docs/ESTADO.md) · architecture : [docs/arquitectura.md](docs/arquitectura.md) · outils : [docs/herramientas-locales.md](docs/herramientas-locales.md).

Sans filtres propres de sujets ni sermons : tout sujet coule vers le modèle que vous choisissez ; les seuls limites propres sont opérationnelles (secrets, confirmation pour le destructif/conséquent, anti-SSRF, pas de shell caché) et ce que le fournisseur/modèle refuse se déclare comme sa décision, sans déguisement : [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md).

En attente déclarés, non déguisés : numéro propre de WhatsApp pour l'envoi réel, test de voix/OCR sur le téléphone réel du propriétaire, iPhone conçu mais non construit —il exige Mac/Xcode—, APK signé avec une clé locale —pas Play Store ; Chase ne dépend d'aucune boutique— et mesure réelle d'économie de 14 jours pour confirmer la projection annuelle. Audit d'élagage du dépôt : [docs/auditoria-poda-repo.md](docs/auditoria-poda-repo.md).

## Soutenez Chase

Chase est gratuit et open source sous licence MIT, et il le restera. S'il vous est utile et que vous voulez soutenir son développement, vous pouvez faire un don volontaire par les canaux ci-dessous. Donner n'est pas une condition pour l'utiliser, n'achète ni fonctions ni support, et ne change pas la licence.

- **Binance Pay ID (UID Binance) :** `73300140`

<details>
<summary>Don en cryptomonnaies</summary>

- **USDT (réseau BEP20 / BNB Smart Chain) :** `0x21a82b85832c9bd69f09481ade36322aff25d125`
- **BTC (réseau Bitcoin) :** `16QGQmpUQBnkSLtwcQQk8oYvLP9Er6EJQT`
- **TRX (réseau Tron / TRC20) :** `TT3zts896npdPcZgv8wTtJRQV7TJzSxaxv`

Avant d'envoyer des cryptomonnaies, vérifiez toujours le réseau et l'adresse complète dans cette section : envoyer au mauvais réseau peut faire perdre les fonds. Pour USDT utilisez seulement le réseau BEP20 indiqué ci-dessus et pour TRX seulement le réseau Tron (TRC20) ; dépôt minimum de TRX sur Binance : plus de 0,99 TRX.

</details>

PayPal s'activera quand il existera un lien public `paypal.me` confirmé ; par confidentialité aucun courrier personnel n'est publié.

---

<div align="center">

**Chase ne veut pas être l'agent qui parle le plus. Il veut être celui qui fait le plus de travail par token.**

🐶 *Petit, fidèle et toujours attentif — sans dépenser de trop.*

</div>
