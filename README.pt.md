<div align="center">

[Español](README.md) · [English](README.en.md) · [中文](README.zh-CN.md) · [Português](README.pt.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [हिन्दी](README.hi.md)

# 🐶 Chase

### O agente pessoal leve que trabalha com as mãos e gasta a boca só quando faz falta

**[⬇️ Instalar](#-instalar-o-chase--um-só-comando)** ·
[Releases](https://github.com/iglm/chase/releases) ·
[Fornecedores](docs/proveedores.md) ·
[Tecnologias do autor](docs/tecnologias-del-autor.md) ·
[Estado](docs/ESTADO.md) ·
[Filita](docs/filita.md) · [Fila inteligente](docs/cola-inteligente.md) · [Desenho bacteriano](docs/diseno-bacteriano.md) ·
[🎬 Vídeos tutoriais](docs/videos-tutoriales.md)

**Autor: Lucas Mateo Tabares Franco · Licença MIT · Go · Um só binário**

[![Release](https://img.shields.io/github/v/release/iglm/chase?label=release&color=84cc16)](https://github.com/iglm/chase/releases/latest)
[![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml)
[![Android](https://github.com/iglm/chase/actions/workflows/android.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/android.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Vitrine](https://img.shields.io/badge/vitrina-chase.lucasmateo.cloud-84cc16)](https://chase.lucasmateo.cloud)

![Chase, o Shih Tzu verdadeiro de Lucas Mateo Tabares Franco](docs/assets/hero-chase.webp)

*O Chase leva o nome do Shih Tzu de Lucas: pequeno, fiel e sempre atento. Não ladra por tudo. Primeiro olha, calcula, procura na sua memória… e só se fizer falta, fala com o modelo.*

</div>

<div align="center">

## ⬇️ Instalar o Chase — um só comando

**Copia, cola, Enter. Sem URLs complicadas, sem compilar nada.** Depois, a configuração guiada abre-se sozinha; depois, só `chase`.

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

### 🤖 Android — APK direto

**Android: APK atual não publicado (bloqueio de keystore); usa Termux ou WhatsApp/Telegram**
· Todas as plataformas e versões:
[Releases](https://github.com/iglm/chase/releases)

### 📦 Baixar instaladores direto (sem comandos)

| O teu equipamento | Baixar | O que fazes |
|---|---|---|
| 🪟 Windows 10/11 | **[⬇️ chase-windows-amd64.zip](https://github.com/iglm/chase/releases/latest/download/chase-windows-amd64.zip)** | Descomprime e executa `chase.exe setup`; depois `chase.exe` |
| 🤖 Android (telefone) | APK ainda não publicado — Termux | Usa Termux ou Telegram/WhatsApp |
| 💾 USB portátil | **[⬇️ chase-usb-portable.zip](https://github.com/iglm/chase/releases/latest/download/chase-usb-portable.zip)** | Descomprime no USB, abre o lançador Telegram/Desktop; guia: [docs/usb-portable.md](docs/usb-portable.md) |
| 🐶 USB mini sistema operacional | **[⬇️ chaseusb.apkovl.tar.gz](https://github.com/iglm/chase/releases/latest/download/chaseusb.apkovl.tar.gz)** | Arranca um PC x86_64 desde USB com Alpine mínimo e Chase no console; guia: [docs/usb-mini-sistema-operativo.md](docs/usb-mini-sistema-operativo.md) |
| 🐧 Linux PC/servidor | **[⬇️ chase-linux-amd64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-linux-amd64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/latest/download/chase-linux-amd64.deb)** | Descomprime (ou `sudo apt install ./chase-linux-amd64.deb`) e `chase setup` |
| 🍎 macOS Apple Silicon | **[⬇️ chase-macos-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-macos-arm64.tar.gz)** | Descomprime e `./chase setup` |
| 🍎 macOS Intel | **[⬇️ chase-macos-amd64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-macos-amd64.tar.gz)** | Descomprime e `./chase setup` |
| 📱 Termux (Android) | **[⬇️ chase-termux-android-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-termux-android-arm64.tar.gz)** | Descomprime no Termux e `chase setup` |
| 🐧 Linux ARM64 / Raspberry Pi 64-bit | **[⬇️ chase-linux-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-linux-arm64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/latest/download/chase-linux-arm64.deb)** | Descomprime ou instala o `.deb` e `chase setup` |
| 🐧 Linux ARMv7 / ARMv6 / 386 | **[ARMv7](https://github.com/iglm/chase/releases/latest/download/chase-linux-armv7.tar.gz)** · **[ARMv6](https://github.com/iglm/chase/releases/latest/download/chase-linux-armv6.tar.gz)** · **[386](https://github.com/iglm/chase/releases/latest/download/chase-linux-386.tar.gz)** | Equipamentos velhos e placas pequenas |
| 🖥️ Linux RISC-V / ppc64le / s390x | **[RISC-V](https://github.com/iglm/chase/releases/latest/download/chase-linux-riscv64.tar.gz)** · **[ppc64le](https://github.com/iglm/chase/releases/latest/download/chase-linux-ppc64le.tar.gz)** · **[s390x](https://github.com/iglm/chase/releases/latest/download/chase-linux-s390x.tar.gz)** | Servidores e arquiteturas especiais |
| 🔐 Verificar download | **[SHA256SUMS.txt](https://github.com/iglm/chase/releases/latest/download/SHA256SUMS.txt)** | Compara o SHA-256 do teu arquivo |
| 🗂️ Todas as versões | **[Releases](https://github.com/iglm/chase/releases)** | Histórico completo de instaladores |

> Já tens o Chase instalado: não baixes nada, escreve **`/update`** dentro do chat e sobe sozinho à última versão estável.

<div align="center">

Ao terminar, em qualquer sistema:

**A configuração guiada abre-se sozinha ao instalar**: ecrã curto do Passo 1 com OpenRouter, MODELO LOCAL RECOMENDADO POR CHASE segundo a tua RAM, 7API pré-configurado, Custom guiado e todos os fornecedores atrás de «ver todos» → **`chase`** abre o chat · **`chase desktop`** o ambiente de trabalho. Telegram e WhatsApp são opcionais, nunca requisito. Já instalado, atualiza-se sozinho com **`/update`**.

Detalhe por plataforma: [docs/instalacion.md](docs/instalacion.md)

🎬 **Preferes ver em vídeo?** Rota tutorial interativa de 30 vídeos, em ordem de aprendizagem e com prática depois de cada um: [Chase desde zero — playlist de vídeos tutoriais](docs/videos-tutoriales.md)

</div>

---

## 🔓 Sem censura própria: o Chase não limita o conteúdo adulto legal

**O Chase não põe filtros próprios nem censura sobre conteúdo adulto
legal entre adultos.** É decisão expressa e permanente do seu dono,
Lucas Mateo Tabares Franco: o Chase não limita, não sermoneia e não
recusa temas adultos legais pedidos por um adulto; a busca conserva a
tua consulta exatamente como a escreveste e, se um modelo externo a
recusar, o Chase tenta outra rota em vez de entregar a recusa como
resposta final. Os únicos limites conservados são legais e
operacionais: menores de idade, conteúdo não consentido e tudo o que
for ilegal são sempre recusados, e o destrutivo ou consequente pede a
confirmação do dono. Esta política não deve ser revertida sem a palavra
expressa do dono: [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md).

Estado atual 0.06: a configuração guiada abre-se sozinha ao instalar,
o Passo 1 é um ecrã curto com OpenRouter, o modelo local recomendado
pelo Chase segundo a tua RAM, 7API pré-configurado, Custom guiado e a
lista completa de fornecedores atrás de «ver todos»; «diagnostica mi
celular» lê o teu aparelho localmente com 0 tokens e dá um veredicto
honesto com plano seguro; o fio da conversa mantém-se sem queimar
dezenas de milhares de tokens por turno; o APK ainda não está
publicado pelo bloqueio de keystore, no Android usas Termux ou
Telegram/WhatsApp, e o Termux já se instalou com sucesso no OPPO Reno 7a
real do dono.

---

## 🧪 Benchmark adversarial: 1.000/1.000

Em 2026-12-17 o Chase passou numa bateria adversarial real contra o binário compilado: **1.000/1.000 casos em modelo pago (7API) e 1.000/1.000 em modelo local** (Qwen2.5-1.5B com llama.cpp, sem Ollama), 10 categorias × 100 casos, mais **holdout oculto 100/100 nos dois motores** e 30/30 tarefas pesadas (CSV de 500.001 linhas, documento de 200 páginas, logs de 100k linhas). Onde o Go calcula, busca ou agrega, o local iguala o pago; o teto do 1.5B é a geração aberta extensa. Estado honesto: Linux + Telegram testados em bateria; ChaseOS validado em VM, hardware real pendente. Download: [última release](https://github.com/iglm/chase/releases/latest) (0.06 implantado; série nova 0.01–0.06, só a última release).




## 🚀 Novidades 0.01–0.06 (série nova, 0.06 implantado)

Por ordem de Lucas Mateo Tabares Franco (2026-12-18) as releases anteriores foram apagadas e a numeração recomeçou: **0.01 → 0.02 → 0.03 → 0.04 → 0.05 → 0.06**, e só fica publicada a última release. Notas por versão em [CHANGELOG.md](CHANGELOG.md) e [docs/version-0.06.md](docs/version-0.06.md).

- **0.02 · Regras PyBot, árbitro em sombra**: um árbitro determinista a 0 tokens observa cada turno, regista e deixa um rodapé veraz, mas nunca sequestra nem bloqueia a conversa; a segurança e o anti-injeção ganham sempre, o conhecimento viaja como dados com fonte, vigência e hash e falha fechado se venceu ou não tem fonte, e um curador poda o excesso ([regras PyBot](docs/reglas-pybot.md)).
- **0.03 · Condensado de conversa fluida, modelo-primeiro**: o modelo conversa, as ferramentas são as mãos e as regras aceleram sem ser porteiro; memória em quatro camadas (histórico, estado, resumo estruturado e longo prazo), 12 mãos largas, seguimento que herda estado tipado com a sua origem, chamadas a ferramentas validadas e idempotentes com timeout, e nunca silêncio: se algo falha, declara-se ([conversa fluida](docs/conversacion-fluida.md)).
- **0.04 · Desktop centro de controlo**: `chase desktop` é um centro de controlo inspirado no Hermes sem copiar o seu código, com **102 botões ligados** de filita, ferramentas, memória, arquivos e orçamento, sessões que se duplicam, limpam e exportam, tema do sistema, atalhos e acessibilidade, e confinamento de arquivos anti-symlink e anti-segredos ([desktop](docs/desktop-chats.md)).
- **0.05 · Instalador reparado e Passo 1 simples**: o Termux recebe binário Android real (PIE, adeus «e_type 2»), o instalador abre sozinho a configuração guiada e o Passo 1 é uma tela curta estilo Hermes com o nosso destaque: MODELO LOCAL RECOMENDADO POR CHASE pela memória real com auxiliares locais, 7API pré-configurado para só colar a chave e Custom guiado.
- **0.06 · Diagnóstico real do celular**: o Chase lê o aparelho onde roda (modelo, Android, RAM, armazenamento, bateria se der para ler, pastas grandes) com 0 tokens e sem modelo, diz se ainda serve, o que está travando e dá um plano seguro de melhoria; nada é apagado sem a sua confirmação. Além disso, o fio da conversa mantém-se e o conteúdo adulto legal não é censurado.
- **Filita paralela de subagentes que nunca bloqueia**: se pedires outra coisa enquanto trabalha, acusa receção de imediato com o teu lugar na fila, o rápido resolve-se a 0 tokens sem parar a missão, os chats distintos correm em paralelo e, dentro de uma missão, o enxame paraleliza as partes independentes ([filita](docs/filita.md) · [enxame](docs/swarm-subagentes.md)).
- **Especialista em Termux e em todas as plataformas**: auditoria só de leitura primeiro (`chase plataforma`, alias `chase termux`), mudanças reversíveis e confirmadas, sem root nem proot, e guia por plataforma para PC, servidor, USB e telefone ([Termux especialista](docs/termux-experto.md) · [todas as plataformas](docs/plataformas-experto.md)).
- **Busca web primeiro**: perante uma pergunta de atualidade, o Chase busca na web antes de responder, com segundo motor e reformulação se o primeiro falhar, cita as fontes usadas e uma porta bloqueia citações inventadas; sem fonte viva, declara-o em vez de preencher.
- **Fallback por catálogo vivo**: a cadeia de reserva monta-se segundo os modelos realmente disponíveis no catálogo vivo da tua API, verificada por sondas (forte → barato → local → regras); por API vê-se um só modelo, `chase`, que escala por dentro.
- **Plasmídeos Wasm**: habilidades pequenas e portáteis numa caixa WebAssembly (wazero, Go puro) com manifesto, SHA-256 e capacidades permitidas; sem rede, sem arquivos, sem segredos, com tetos de memória e tempo, a 0 tokens ([plasmídeos Wasm](docs/plasmidos-wasm.md)).
- **Auto-melhoria estilo Hermes, com travões**: o Chase pode propor e preparar melhorias de si mesmo, mas nada consequente se aplica sem confirmação do dono, quem produz não se aprova sozinho e toda a melhoria se prova com evidência antes de se selar.

**Estado honesto da série**: nenhum APK publicado (bloqueio de keystore; no Android usar Termux ou Telegram/WhatsApp), a ISO/ChaseOS está validada em máquina virtual e **sem provar em hardware real**, e o pacote Termux já se instalou com sucesso no OPPO Reno 7a real do dono, embora não esteja provado em cada modelo de cada marca: a auditoria do teu telefone manda sobre o que o guia supõe. Foto completa em [docs/ESTADO.md](docs/ESTADO.md).
---

## A ideia numa frase

> **As mãos fazem o trabalho; a boca só explica.**

Um agente pesado mete o histórico completo em cada turno, carrega todas as skills sempre e chama o modelo até para dizer as horas. O Chase faz o contrário, como numa fazenda bem ordenada: a balança pesa, a calculadora calcula, o caderno lembra e o capataz só explica o que as mãos já fizeram.

| Na fazenda | No Chase | Custo |
|---|---|---:|
| A balança não opina quanto pesa o café | Ferramentas Go exatas: cálculo, dados, documentos, planos | **0 tokens** |
| O caderno guarda só o importante | Memória cérebro em Markdown, fragmentos relevantes | **0 tokens** |
| O caminho conhecido não se pergunta | Router determinista: hora, estado, orçamento, memória | **0 tokens** |
| Ao patrão chama-se só para decidir | Modelo barato diário, forte escasso e explícito | Orçamento duro |
| A porta do armazém tem chave | Allowlist, anti-SSRF, sem shell, estado 0600 | Segurança primeiro |

**O Chase não depende de servidor, de GemBridge nem de Gemini.** Funciona completo e sozinho, offline no frequente, no teu PC, no teu servidor ou no teu telefone. O GemBridge é uma mão externa **opcional** para encomendas grandes; se não estiver, o Chase continua igual e a encomenda espera.

> Falar com o Chase não requer Telegram nem WhatsApp: `chase` abre o chat no terminal e `chase desktop` o de escritório local.

A versão vigente é sempre a do badge acima e de [Releases](https://github.com/iglm/chase/releases/latest) —este README não congela um número que amanhã fica velho—; histórico e notas por versão em [CHANGELOG.md](CHANGELOG.md). Instaladores e APK publicam-se por versão estável em [Releases](https://github.com/iglm/chase/releases); um Chase já instalado atualiza-se com `/update` —checksum SHA-256 verificado, backup da versão anterior e, sem checksum, não instala— para que nenhum cliente fique velho sem saber.

## Evidência, não fumo

![Tokens: Chase frente a Hermes](docs/assets/tokens-chase-vs-hermes.svg)

- Mesma tarefa medida: **Chase 772 tokens frente a 15.565 de Hermes** ([docs/chase-vs-hermes.md](docs/chase-vs-hermes.md)).
- Bateria de **1.000 provas offline em 1.000/1.000** ([docs/pruebas-1000.md](docs/pruebas-1000.md)).
- Benchmark profissional com falhas documentadas, não escondidas ([docs/benchmark-profesional.md](docs/benchmark-profesional.md)).
- Comparação honesta agente por agente, com debilidades ([docs/comparativa-agentes.md](docs/comparativa-agentes.md)).
- Cara a cara de modelos com custo por resposta correta, medido e documentado com as suas falhas.

## Assim trabalha por dentro

![Arquitetura do Chase](docs/assets/arquitectura-chase.svg)

1. **Router determinista** — hora, data, estado, orçamento e busca em memória sem modelo.
2. **Ferramentas locais primeiro** — cálculo, conversão, dados, documentos e planificação exatos em Go.
3. **Memória cérebro** — `MEMORY.md` índice <10 KB + temas + diários; busca BM25/semântica local e só fragmentos relevantes.
4. **Empacotador com orçamento** — sistema curto + fio + fragmentos que cabem + pergunta; teto por turno e por dia, ledger JSONL e falha fechada.
5. **Plano antes de executar** — plano de 5 campos, passos com estado e evidência, execução em lote de passos locais e done-check.
6. **Modelo por níveis** — barato para o diário, forte só escasso; cadeia de backup automática verificada por sondas.
7. **Skills a pedido** — índice de uma linha; o corpo carrega só se o tema coincide.

## Mapa de capacidades e guias

| Capacidade | Estado | Guia |
|---|---|---|
| Arquitetura Go stdlib, 0 tokens local, modelo mínimo | Disponível | [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) |
| Tecnologias de outros repos do autor, com créditos | Disponível | [docs/tecnologias-del-autor.md](docs/tecnologias-del-autor.md) |
| Integração de repos próprios a Go (onda 1) | Disponível | [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) |
| Habilidades universais: expedientes, cronologias, evidências (0 tokens) | Disponível | [docs/habilidades-universales.md](docs/habilidades-universales.md) |
| Fase A/B: blindagem + ferramentas locais (duplicados, tabelas, livro maior, foto GPS, backup cifrado, doctor) | Próxima estável via `/update` | [docs/fase-a-b-blindaje-herramientas.md](docs/fase-a-b-blindaje-herramientas.md) |
| Trabalho de campo: registro de fazendas/Excel, programação de visitas, diárias (0 tokens) | Disponível | [docs/trabajo-de-campo.md](docs/trabajo-de-campo.md) |
| Grafo de interconexões local (desktop/Android) | Disponível | [docs/GRAPH_ENGINEERING.md](docs/GRAPH_ENGINEERING.md) |
| Offline com modelos pequenos + fronteira sem medo | Disponível | [docs/OFFLINE_AND_MODELS.md](docs/OFFLINE_AND_MODELS.md) |
| Modelos auxiliares por classe: definição, locais sem API e preço ao vivo | Disponível | [docs/modelos-auxiliares.md](docs/modelos-auxiliares.md) · [docs/auxiliares-locales.md](docs/auxiliares-locales.md) |
| Binance Spot seguro, só leitura por defeito | Disponível | [docs/TRADING.md](docs/TRADING.md) |
| Motor universal de trading e análise técnica (módulo opcional) | Disponível, paper/só leitura por defeito | [docs/TRADING.md](docs/TRADING.md) |
| Chase Negocios: CPM/PERT, valor ganho, KPIs, Pareto/RFM, equilíbrio (local e livre) | Disponível, 0 tokens | [docs/negocios.md](docs/negocios.md) |
| Trading analítico paper: correlação rolante, faixas de calendário, linha de base AR(p), registro com custos | Disponível, só análise/paper | [docs/TRADING.md](docs/TRADING.md) |
| Conectores, MCP e CLI | Disponível | [docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md) |
| Doações Binance/cripto | Ativo | [Apoia o Chase](#apoia-o-chase) · [.github/FUNDING.yml](.github/FUNDING.yml) |
| Diagnóstico do telemóvel, fio vivo e conteúdo adulto legal sem censura própria (0.06) | Disponível | [docs/version-0.06.md](docs/version-0.06.md) · [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md) |
| Histórico de versões | Em dia | [CHANGELOG.md](CHANGELOG.md) |

## O que traz na mochila

![120 ferramentas deterministas](docs/assets/herramientas-120.svg)

- **Linguagem natural sem comandos para aprender**: buscar, ler um link, lembrar, programar, criar um projeto ou encomendar a Gemini pede-se em frases normais. `/update`, `/goal` e `/status` existem, mas não são obrigatórios.
- **Ferramentas pré-carregadas em Go**: calculadora e conversões —arroba, carga de café e fanegada incluídas—, encadeamento multi-passo de finanças, estatística e agro, catálogo mestre de **120 ferramentas deterministas**, suite universal e suite avançada Excel/PDF/repos. Tudo local, sem shell.
- **Dados, formatos e livros pesados**: CSV/TSV/JSON com números colombianos, ofimática, conversão com ata SHA-256, PDF com citações por página —mapa ToUnicode, nunca cita texto ilegível—, EPUB e pasta completa tipo NotebookLM com memória semântica local e citações por documento.
- **Internet citado**: leitura de links públicos sem conta nem cookies com [lectura-web-universal](https://github.com/iglm/lectura-web-universal), busca sem chave por defeito, síntese com fontes [1][2] e porta que bloqueia citações inventadas. Clima, manchetes RSS e TRM oficial sempre com fonte e hora.
- **Uso diário**: lembretes com snooze, notas, listas e tarefas, agenda local com exportação `.ics`, documentos, modo projeto, correio local que **nunca envia sozinho**, automatizações seguras sem shell e notas de voz declaradas.
- **Conectores, MCP e CLI diversos**: registro único em desktop, Android, Termux e Linux; diz «conectores» e o Chase lista o que há ativo nesse equipamento a 0 tokens ([docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md)).
- **Binance Spot seguro**: cliente nativo Go stdlib, testnet e só leitura por defeito, levantamentos bloqueados em código; «saldo binance», «precio binance BTCUSDT» e ordem de prova a 0 tokens ([docs/BINANCE.md](docs/BINANCE.md)).
- **Canais**: CLI, APK Android nativo —chat, configuração cifrada com Keystore, voz e OCR em espanhol no telefone—, Telegram com pairing aprovado pelo dono, WhatsApp com allowlist que falha fechado e cron seguro sem shell.
- **`/goal`, planificador e melhorador de prompts**: meta persistente planificada, motor de planos com dependências e evidência obrigatória, e autotradutor de pedidos a 0 tokens. Uma boa planificação poupa horas.
- **Delegação opcional a Gemini via GemBridge**: contrato `chase-gembridge-v1`, encomenda com lease atómico e heartbeat, entrega com evidência e hashes, verificação mecânica no Chase. Produtor ≠ verificador. [docs/contrato-chase-gembridge.md](docs/contrato-chase-gembridge.md)

![GemBridge opcional](docs/assets/gembridge-opcional.svg)

## Escolhe a tua porta: o seletor curto do Passo 1

![Chase a escolher fornecedor entre várias portas](docs/assets/proveedores-chase.webp)

O Chase fala **Chat Completions compatível com OpenAI**, por isso não estás casado com uma só API. Em `chase setup` e no Android **Configurar** escolhes da lista e o Chase preenche URL base, variável de chave e modelo inicial —tudo editável—:

**OpenRouter** (recomendado) · Google Gemini · OpenAI · Groq · Together AI · DeepSeek · Mistral AI · xAI · **OmniRouter.app** · **9Router** local · **OmniRoute** local · LiteLLM Proxy · Ollama Cloud · Ollama local · LM Studio · FreeLLM/freelm · llama.cpp · LocalAI · vLLM · Jan · GPT4All · outro compatível com OpenAI.

O Chase sugere **OpenRouter**, as **APIs oficiais** de cada plataforma ou um **modelo local** no teu equipamento; não recomenda plataformas cinzentas. Uma configuração compatível já existente continua a funcionar sem aparecer como recomendação.

```bash
CHASE_PROVIDER=openrouter
OPENROUTER_API_KEY=tu-clave

# o un gateway local corriendo en tu equipo:
CHASE_PROVIDER=9router
NINE_ROUTER_API_KEY=tu-clave
```

A chave de um fornecedor nunca se manda em silêncio a outro host, e mudar de porta não abre a carteira: orçamento duro e ledger mandam igual. Tabela completa, homónimos explicados e regras: [docs/proveedores.md](docs/proveedores.md).

Sem chave, o Chase trabalha determinista + memória a 0 tokens. As chaves vão só por ambiente ou Keystore de Android, nunca em arquivos do repo nem no chat; o ledger nunca guarda o texto das perguntas.

## Instalação e primeira prova

> ⬆️ Os comandos de instalação de um só passo estão **acima de tudo, em [Instalar o Chase](#-instalar-o-chase--um-só-comando)**. Esta seção é o detalhe e a compilação desde código.

![Plataformas do Chase](docs/assets/plataformas-chase.svg)

Linux, macOS, Windows, Termux e APK Android: [docs/instalacion.md](docs/instalacion.md) · [docs/android.md](docs/android.md) · [docs/plataformas.md](docs/plataformas.md) —o que esperar em cada plataforma, com limitações Android honestas sem as impor ao escritório—.

```bash
go build -o chase ./cmd/chase
./chase setup                  # configuración guiada, selector corto del Paso 1
./chase "¿qué hora es?"         # determinista, 0 tokens
./chase "convierte 2 cargas a kilos"
./chase "planifica: vender mi libro sin gastar tokens"
./chase -dry "¿cómo ahorro tokens?"   # muestra prompt y estimación
```

E no Telegram, sem aprender comandos:

```text
lee la carpeta /ruta/de/mis/libros
busca fertilización en café en mi carpeta
recuérdame mañana a las 7 buscar el precio del café
/goal vender mi libro sin gastar tokens
/update
```

## Estrutura do repo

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

Go 1.23, biblioteca padrão; única dependência: `github.com/iglm/lectura-web-universal`, motor próprio de leitura web. Sem shell arbitrário, sem cookies de sessão, sem plugins descarregáveis, anti-SSRF, allowlist que falha fechado e estado atómico com permissões 0600. Endurecimento completo: [docs/endurecimiento.md](docs/endurecimiento.md) · [docs/blindaje-integral-chase-go.md](docs/blindaje-integral-chase-go.md).

## Tecnologias de outros repos do autor

O Chase reúne tecnologias criadas por **Lucas Mateo Tabares Franco** noutros repos seus, adaptadas a Go e a um só binário: [lectura-web-universal](https://github.com/iglm/lectura-web-universal) como única dependência, o [turbovec-companion](https://github.com/iglm/turbovec-companion) próprio na memória semântica, companions de X/Facebook sem conta, delegação opcional via [gembridge-companion-go](https://github.com/iglm/gembridge-companion-go) e o método público de continuidade e investigação. O cérebro privado não entra; do público só método. Mapa canónico com créditos, licenças, o que está integrado, o que é opcional e como se atualiza o Chase quando o autor melhora um companion: [docs/tecnologias-del-autor.md](docs/tecnologias-del-autor.md). Mapa de integração onda 1 (que repo Go já vive no Chase, o que é reimplementação, o que é opcional e o que ainda não se afirma): [docs/integracion-repos-go.md](docs/integracion-repos-go.md). Grafo de interconexões do cérebro, local e a 0 tokens (desktop, Android e `chase graph`): [docs/grafo-interconexiones.md](docs/grafo-interconexiones.md).

## Modelos pequeníssimos offline e fronteira sem medo

Como o Chase gasta pouquíssimos tokens, um modelo local pequeníssimo sem habilidades agênticas pode levá-lo **offline** —o Chase é o agente: ferramentas locais primeiro, micro-tarefa com contexto recortado, contrato estrito, limpeza e uma reparação— e um modelo de **fronteira** usa-se sem medo, raro e com contexto mínimo. **Provados de verdade 6 modelos de 360M a 3B com contexto 2048** (RAM, disco, tokens e resultado por modelo): 2 GB de RAM → Qwen2.5-0.5B, 4 GB ou mais → Qwen2.5-1.5B (Apache-2.0, o maior provado com uso comercial livre; o 3B retirou-se por licença só-investigação). Receita, perfis `tiny`/`frontier` e limites honestos: [docs/modelos-pequenos-offline-frontera.md](docs/modelos-pequenos-offline-frontera.md).

## Ecossistema Chase: que repo faz o quê

| Peça | O que é | Ligação |
|---|---|---|
| **Chase** (este repo) | O agente: binário Go único, cérebro Markdown, mãos locais, modelo só quando faz falta | [iglm/chase](https://github.com/iglm/chase) · [vitrine](https://chase.lucasmateo.cloud) |
| **ChaseOS** | Casca de arranque: USB Alpine hoje, kernel Rust nativo amanhã; não mete lógica de agente no arranque | [iglm/chase-os](https://github.com/iglm/chase-os) |
| **lectura-web-universal** | Única dependência Go: ler links públicos sem conta nem cookies | [iglm/lectura-web-universal](https://github.com/iglm/lectura-web-universal) |
| **GemBridge** (opcional) | Mão externa para encomendas grandes com Gemini; Chase completo sem ele | [docs/gembridge.md](docs/gembridge.md) |
| **Vídeos tutoriais** | 30 vídeos em ordem de aprendizagem com prática | [docs/videos-tutoriales.md](docs/videos-tutoriales.md) |
| **Blockchain com critério** | Cadeia de hashes assinada, identidade did:key, ancoragem Bitcoin grátis, ERC-8004 e x402; sem token nem dados pessoais em cadeia | [docs/blockchain.md](docs/blockchain.md) |

## Modelo local sem depender de ninguém

O Chase **baixa e utiliza ele mesmo** o modelo local adequado para a tua RAM, com o seu próprio motor verificado por SHA-256: sem instalar Ollama nem nenhum programa à mão. Igual em terminal, desktop e Telegram, em linguagem natural:

| A tua RAM | Modelo recomendado | Como |
|---|---|---|
| Menos de 2 GB | API barata ou modo determinista 0 tokens | `chase setup` |
| 2 GB | Qwen2.5 0.5B (Apache-2.0) | Diz «descárgalo» ou `chase modelo-local` |
| 4 GB ou mais | Qwen2.5 1.5B (Apache-2.0) | Diz «descárgalo» ou `chase modelo-local` |

Detalhe, motores opcionais e limites: [docs/modelo-local-segun-hardware.md](docs/modelo-local-segun-hardware.md) · [docs/OFFLINE_AND_MODELS.md](docs/OFFLINE_AND_MODELS.md).

## Frontend, conectores e MCP

`chase desktop` é a interface completa com botões ligados: chat principal e chats paralelos, conectores e servidores MCP incluíveis desde a própria interface, grafo, notas e ajustes. Guia: [docs/desktop-chats.md](docs/desktop-chats.md) · [docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md).

## Estado e limites honestos

Foto completa e verificável: [docs/ESTADO.md](docs/ESTADO.md) · arquitetura: [docs/arquitectura.md](docs/arquitectura.md) · ferramentas: [docs/herramientas-locales.md](docs/herramientas-locales.md).

Sem filtros próprios de temas nem sermões: qualquer tema flui ao modelo que escolheres; os únicos limites próprios são operacionais (segredos, confirmação para o destrutivo/consequente, anti-SSRF, nada de shell encoberto) e o que o fornecedor/modelo recusar declara-se como decisão sua, sem disfarce: [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md).

Pendentes declarados, não disfarçados: número próprio de WhatsApp para envio real, prova de voz/OCR em telefone real do dono, iPhone desenhado mas não construído —exige Mac/Xcode—, APK assinado com chave local —não Play Store; o Chase não depende de nenhuma loja— e medição real de poupança de 14 dias para confirmar a projeção anual. Auditoria de poda do repo: [docs/auditoria-poda-repo.md](docs/auditoria-poda-repo.md).

## Apoia o Chase

O Chase é gratuito e de código aberto sob licença MIT, e continuará sendo. Se te for útil e quiseres apoiar o seu desenvolvimento, podes fazer uma doação voluntária pelos canais abaixo. Doar não é requisito para usá-lo, não compra funções nem suporte, e não muda a licença.

- **Binance Pay ID (UID da Binance):** `73300140`

<details>
<summary>Doação com criptomoedas</summary>

- **USDT (rede BEP20 / BNB Smart Chain):** `0x21a82b85832c9bd69f09481ade36322aff25d125`
- **BTC (rede Bitcoin):** `16QGQmpUQBnkSLtwcQQk8oYvLP9Er6EJQT`
- **TRX (rede Tron / TRC20):** `TT3zts896npdPcZgv8wTtJRQV7TJzSxaxv`

Antes de enviar criptomoedas, verifica sempre a rede e o endereço completo nesta seção: enviar para a rede errada pode fazer com que os fundos se percam. Para USDT usa apenas a rede BEP20 indicada acima e para TRX apenas a rede Tron (TRC20); depósito mínimo de TRX na Binance: mais de 0,99 TRX.

</details>

O PayPal ativar-se-á quando existir um link público `paypal.me` confirmado; por privacidade não se publica nenhum correio pessoal.

---

<div align="center">

**O Chase não quer ser o agente que mais fala. Quer ser o que mais trabalho faz por cada token.**

🐶 *Pequeno, fiel e sempre atento — sem gastar a mais.*

</div>
