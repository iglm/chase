<div align="center">

[Español](README.md) · [English](README.en.md) · [中文](README.zh-CN.md) · [Português](README.pt.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [हिन्दी](README.hi.md)

# 🐶 Chase

### 用手干活、只在必要时才动嘴的轻量个人智能体

**[⬇️ 安装](#-安装-chase--一条命令)** ·
[Releases](https://github.com/iglm/chase/releases) ·
[提供者](docs/proveedores.md) ·
[作者的技术](docs/tecnologias-del-autor.md) ·
[状态](docs/ESTADO.md) ·
[Filita](docs/filita.md) · [智能队列](docs/cola-inteligente.md) · [细菌式设计](docs/diseno-bacteriano.md) ·
[🎬 教程视频](docs/videos-tutoriales.md)

**作者：Lucas Mateo Tabares Franco · MIT 许可证 · Go · 单一二进制**

[![Release](https://img.shields.io/github/v/release/iglm/chase?label=release&color=84cc16)](https://github.com/iglm/chase/releases/latest)
[![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml)
[![Android](https://github.com/iglm/chase/actions/workflows/android.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/android.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![展厅](https://img.shields.io/badge/vitrina-chase.lucasmateo.cloud-84cc16)](https://chase.lucasmateo.cloud)

![Chase，Lucas Mateo Tabares Franco 真正的西施犬](docs/assets/hero-chase.webp)

*Chase 以 Lucas 的西施犬命名：小巧、忠诚、始终警觉。它不为一切吠叫。先看、先算、先查记忆……只有必要时，才和模型说话。*

</div>

<div align="center">

## ⬇️ 安装 Chase — 一条命令

**复制、粘贴、回车。没有复杂的 URL，不用编译任何东西。**之后，引导设置会自动打开；然后只需 `chase`。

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

### 🤖 Android — 直接 APK

**Android：[⬇️ 下载 Chase.apk](https://github.com/iglm/chase/releases/latest/download/Chase.apk)** — APK 已用 Chase 的稳定密钥签名；在手机上打开它，如 Android 询问，请允许从浏览器安装。
· 所有平台和版本：
[Releases](https://github.com/iglm/chase/releases)

### 📦 直接下载安装程序（无命令）

| 你的设备 | 下载 | 你要做什么 |
|---|---|---|
| 🪟 Windows 10/11 | **[⬇️ chase-windows-amd64.zip](https://github.com/iglm/chase/releases/latest/download/chase-windows-amd64.zip)** | 解压并运行 `chase.exe setup`；然后 `chase.exe` |
| 🤖 Android（手机） | **[⬇️ Chase.apk](https://github.com/iglm/chase/releases/latest/download/Chase.apk)** | 下载、打开文件并安装；如有旧版 Chase APK，请先卸载 |
| 💾 便携 USB | **[⬇️ chase-usb-portable.zip](https://github.com/iglm/chase/releases/latest/download/chase-usb-portable.zip)** | 解压到 USB，打开 Telegram/Desktop 启动器；指南：[docs/usb-portable.md](docs/usb-portable.md) |
| 🐶 USB 迷你操作系统 | **[⬇️ chaseusb.apkovl.tar.gz](https://github.com/iglm/chase/releases/latest/download/chaseusb.apkovl.tar.gz)** | 用最小 Alpine 和控制台中的 Chase 从 USB 启动 x86_64 电脑；指南：[docs/usb-mini-sistema-operativo.md](docs/usb-mini-sistema-operativo.md) |
| 🐧 Linux 电脑/服务器 | **[⬇️ chase-linux-amd64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-linux-amd64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/latest/download/chase-linux-amd64.deb)** | 解压（或 `sudo apt install ./chase-linux-amd64.deb`）并 `chase setup` |
| 🍎 macOS Apple Silicon | **[⬇️ chase-macos-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-macos-arm64.tar.gz)** | 解压并 `./chase setup` |
| 🍎 macOS Intel | **[⬇️ chase-macos-amd64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-macos-amd64.tar.gz)** | 解压并 `./chase setup` |
| 📱 Termux（Android） | **[⬇️ chase-termux-android-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-termux-android-arm64.tar.gz)** | 在 Termux 中解压并 `chase setup` |
| 🐧 Linux ARM64 / Raspberry Pi 64 位 | **[⬇️ chase-linux-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-linux-arm64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/latest/download/chase-linux-arm64.deb)** | 解压或安装 `.deb` 并 `chase setup` |
| 🐧 Linux ARMv7 / ARMv6 / 386 | **[ARMv7](https://github.com/iglm/chase/releases/latest/download/chase-linux-armv7.tar.gz)** · **[ARMv6](https://github.com/iglm/chase/releases/latest/download/chase-linux-armv6.tar.gz)** · **[386](https://github.com/iglm/chase/releases/latest/download/chase-linux-386.tar.gz)** | 旧设备和小板子 |
| 🖥️ Linux RISC-V / ppc64le / s390x | **[RISC-V](https://github.com/iglm/chase/releases/latest/download/chase-linux-riscv64.tar.gz)** · **[ppc64le](https://github.com/iglm/chase/releases/latest/download/chase-linux-ppc64le.tar.gz)** · **[s390x](https://github.com/iglm/chase/releases/latest/download/chase-linux-s390x.tar.gz)** | 服务器和特殊架构 |
| 🔐 验证下载 | **[SHA256SUMS.txt](https://github.com/iglm/chase/releases/latest/download/SHA256SUMS.txt)** | 比较你文件的 SHA-256 |
| 🗂️ 所有版本 | **[Releases](https://github.com/iglm/chase/releases)** | 安装程序完整历史 |

> 你已安装 Chase：什么都不用下载，在聊天中输入 **`/update`**，它会自己升到最新稳定版。

<div align="center">

结束时，在任何系统上：

**安装时引导配置会自动打开**：第 1 步短屏幕包含 OpenRouter、按你的内存推荐的 MODELO LOCAL RECOMENDADO POR CHASE、预配置的 7API、引导式 Custom，以及藏在“查看全部”后面的所有提供商 → **`chase`** 打开聊天 · **`chase desktop`** 打开桌面。Telegram 和 是可选的，绝不是必需品。安装后，它会用 **`/update`** 自己更新。

各平台详情：[docs/instalacion.md](docs/instalacion.md)

🎬 **更想看视频？** 30 个视频的互动教程路线，按学习顺序，每个之后有练习：[Chase 从零开始 — 教程视频播放列表](docs/videos-tutoriales.md)

</div>

---

## 🔓 没有自己的审查：Chase 不限制合法的成人内容

**Chase 不对成年人之间的合法成人内容添加自己的过滤或审查。**
这是其所有者 Lucas Mateo Tabares Franco 明确而永久的决定：Chase 不限制、
不说教、不拒绝成年人请求的合法成人话题；搜索会原样保留你写的查询，
如果外部模型拒绝，Chase 会尝试另一条路径，而不是把拒绝当作最终答案。
唯一保留的边界是法律和操作边界：未成年人、非自愿内容和一切非法内容
始终被拒绝，破坏性或重大操作需要所有者确认。没有所有者的明确表态，
不得推翻这项政策：[docs/sin-filtros-propios.md](docs/sin-filtros-propios.md)。

当前 0.06 状态：安装时引导配置会自动打开，第 1 步是一个短屏幕，
包含 OpenRouter、Chase 按你的内存推荐的本地模型、预配置的 7API、
引导式 Custom，以及藏在“查看全部”后面的完整提供商列表；
“diagnostica mi celular”以 0 tokens 在本地读取你的设备，给出诚实的
结论和安全的改进计划；对话线索得以保持，不会每轮烧掉数万 tokens；
APK 现已发布并用 Chase 的稳定密钥签名（上方直接下载），在 Android 上可直接安装，也可继续使用 Termux 或 Telegram，而

---

## 🧪 对抗基准：1,000/1,000

2026-12-17，Chase 对编译后的二进制文件通过了真实对抗测试：**付费模型（7API）1,000/1,000，本地模型 1,000/1,000**（Qwen2.5-1.5B + llama.cpp，无需 Ollama），10 个类别 × 100 个案例，另加**隐藏保留集双引擎 100/100**和 30/30 重任务（500,001 行 CSV、200 页文档、10 万行日志）。Go 负责计算、搜索或聚合时，本地与付费持平；1.5B 的上限在于长篇开放生成。诚实状态：Linux + Telegram 已通过电池测试；ChaseOS 已在虚拟机验证，真实硬件待测。下载：[最新版本](https://github.com/iglm/chase/releases/latest)（0.20 已部署；新系列 0.01–0.29，仅最新版本）。




## 🚀 0.01–0.29 新内容（新系列，0.25 已部署）

**0.29：** 确定性数据科学回退在无模型或降级模式下也会认领：「haz una prueba t: A: 10 12 11 13; B: 14 15 13 16」以 Go 以 0 token 回答，而不是降级；模型健康时模型优先占主导，闲聊或意见不会被劫持。详情见 [docs/version-0.29.md](docs/version-0.29.md)。

**0.28：** 0 token 本地数据科学：t 检验、ANOVA、卡方、置信区间和带 p 值的多元回归；带重采样、季节性和区间预测的时间序列；地块地理与土壤 IDW 地图；Tukey 箱线图、分组柱状图和 PNG 附件。模型负责决策与综合，Go 负责执行。详情见 [docs/version-0.28.md](docs/version-0.28.md)。

**0.25：** 在 Go 中完整收获 jcode 与 OpenCode 并附测试（修剪已见过的搜索行、带缓存丢失提示的稳定前缀、每会话上下文上限、Plan/Build 模式、allow/ask/deny 权限、防循环守卫、按引用加载 AGENTS.md），带轨迹、路线和 token 的思考块**默认关闭**：仅在所有者要求时显示。详情见 [docs/version-0.25.md](docs/version-0.25.md)。

按 Lucas Mateo Tabares Franco 的命令（2026-12-18），以前的版本已被删除，编号重新开始：**0.01 → 0.02 → 0.03 → 0.04 → 0.05 → 0.06**，且只保留最新版本发布。各版本说明见 [CHANGELOG.md](CHANGELOG.md) 和 [docs/version-0.06.md](docs/version-0.06.md)。

- **0.02 · PyBot 规则，影子裁判**：一个 0 token 的确定性裁判观察每一轮、记录并留下真实的页脚，但从不劫持或阻塞对话；安全与防注入永远优先，知识以带来源、有效期和哈希的数据形式传递，过期或无来源时封闭失败，策展人修剪冗余（[PyBot 规则](docs/reglas-pybot.md)）。
- **0.03 · 流畅对话浓缩，模型优先**：模型负责对话，工具是双手，规则加速但不守门；四层记忆（历史、状态、结构化摘要和长期），12 只宽手，后续问题继承带来源的类型化状态，工具调用经验证、幂等且有超时，永不沉默：失败会被声明（[流畅对话](docs/conversacion-fluida.md)）。
- **0.04 · 桌面控制中心**：`chase desktop` 是受 Hermes 启发但不复制其代码的控制中心，有 **102 个已接线的按钮**，涵盖小队列、工具、记忆、文件和预算，会话可复制、清空和导出，系统主题、快捷键和无障碍，以及防符号链接、防秘密的文件隔离（[桌面](docs/desktop-chats.md)）。
- **0.05 · 安装器修复与简单第一步**：Termux 获得真正的 Android 二进制文件（PIE，不再有 “e_type 2”），安装器会自动打开引导设置，第一步是 Hermes 风格的短屏幕并突出我们的选项：按真实内存推荐的 MODELO LOCAL RECOMENDADO POR CHASE 及本地辅助模型、预配置的 7API（只需粘贴密钥）和引导式 Custom。
- **0.06 · 真正的手机诊断**：Chase 读取它运行的设备（型号、Android、内存、存储、可读时的电池、大文件夹），0 token、无需模型，告诉你它是否还能用、什么在拖慢它，并给出安全的改进计划；未经你确认不会删除任何东西。 此外，对话线索得以保持，合法成人内容不被审查。
- **永不阻塞的并行子代理小队列**：它工作时你提出别的要求，它会立即确认并告知你在队列中的位置，快速的确定性工作以 0 token 解决而不停止任务，不同聊天并行运行，任务内部蜂群并行处理独立部分（[小队列](docs/filita.md) · [蜂群](docs/swarm-subagentes.md)）。
- **Termux 与所有平台专家**：先只读审计（`chase plataforma`，别名 `chase termux`），可逆且经确认的更改，无需 root 和 proot，并有针对 PC、服务器、USB 和手机的各平台指南（[Termux 专家](docs/termux-experto.md) · [所有平台](docs/plataformas-experto.md)）。
- **先搜索网络**：面对时事问题，Chase 先搜索网络再回答，第一个引擎失败时用第二个引擎并改写查询，引用所用来源，一道门拦截虚构引用；没有活来源时它会声明，而不是填充。
- **按活目录回退**：回退链根据你的 API 活目录中真正可用的模型构建，经探针验证（强 → 便宜 → 本地 → 规则）；通过 API 只看到一个模型 `chase`，它在内部自动扩展。
- **Wasm 质粒**：WebAssembly 盒子（wazero，纯 Go）中的小型便携技能，带清单、SHA-256 和允许的能力；无网络、无文件、无秘密，有内存和时间上限，0 token（[Wasm 质粒](docs/plasmidos-wasm.md)）。
- **Hermes 式自我改进，带刹车**：Chase 可以提议并准备自身的改进，但任何有后果的更改未经所有者确认都不会应用，生产者从不自我批准，每项改进在封存前都以证据测试。

**该系列的诚实状态**：Android APK 现已发布并用 Chase 的稳定密钥签名（上方直接下载；如有旧 APK 请先卸载，因为签名已变更），ISO/ChaseOS 已在虚拟机中验证，**尚未在真实硬件上测试**，而 Termux 包已经成功安装在所有者真实的 OPPO Reno 7a 上，尽管尚未在每个品牌的每个型号上测试：你手机的审计结果高于指南的假设。完整图景见 [docs/ESTADO.md](docs/ESTADO.md)。
---

## 一句话的想法

> **手做工作；嘴只负责解释。**

沉重的智能体把完整历史塞进每一轮，总是加载所有 skills，甚至为了报时也调用模型。Chase 做相反的事，如同在井井有条的农场：秤负责称重，计算器负责计算，笔记本负责记忆，管家只解释手已经做完的事。

| 在农场 | 在 Chase 中 | 成本 |
|---|---|---:|
| 秤不发表咖啡多重的意见 | 精确的 Go 工具：计算、数据、文档、计划 | **0 tokens** |
| 笔记本只保存重要的 | Markdown 大脑记忆，相关片段 | **0 tokens** |
| 熟路不用问 | 确定性路由器：时间、状态、预算、记忆 | **0 tokens** |
| 只为做决定才叫主人 | 日常便宜模型，强模型稀少且明确 | 硬预算 |
| 仓库门有锁 | Allowlist、anti-SSRF、无 shell、状态 0600 | 安全优先 |

**Chase 不依赖服务器、GemBridge 或 Gemini。** 它完整地、独立地工作，常见任务离线，在你的电脑、服务器或手机上。GemBridge 是用于大委托的**可选**外部之手；如果它不在，Chase 照常，委托等待。

> 和 Chase 说话不需要 Telegram 或：`chase` 打开终端聊天，`chase desktop` 打开本地桌面版。

现行版本始终是上方徽章和 [Releases](https://github.com/iglm/chase/releases/latest) 的版本——本 README 不冻结一个明天就过时的数字——；历史和各版本说明在 [CHANGELOG.md](CHANGELOG.md)。安装程序和 APK 按稳定版在 [Releases](https://github.com/iglm/chase/releases) 发布；已安装的 Chase 用 `/update` 更新——SHA-256 校验和已验证、备份上一版本、没有校验和就不安装——让任何客户都不会不知不觉地变旧。

## 证据，不是烟雾

![Tokens：Chase 对比 Hermes](docs/assets/tokens-chase-vs-hermes.svg)

- 同一工作测量：**Chase 772 tokens 对 Hermes 15.565**（[docs/chase-vs-hermes.md](docs/chase-vs-hermes.md)）。
- **1.000 项离线测试，1.000/1.000** 的测试组（[docs/pruebas-1000.md](docs/pruebas-1000.md)）。
- 专业基准，失败有记录、不隐藏（[docs/benchmark-profesional.md](docs/benchmark-profesional.md)）。
- 诚实的逐智能体比较，带弱点（[docs/comparativa-agentes.md](docs/comparativa-agentes.md)）。
- 模型面对面，按每个正确答案的成本测量并记录其失败。

## 内部如何工作

![Chase 架构](docs/assets/arquitectura-chase.svg)

1. **确定性路由器** — 时间、日期、状态、预算和记忆搜索，无模型。
2. **本地工具优先** — Go 中精确的计算、转换、数据、文档和规划。
3. **大脑记忆** — `MEMORY.md` 索引 <10 KB + 主题 + 日记；本地 BM25/语义搜索，仅相关片段。
4. **带预算的打包器** — 短系统 + 线程 + 装得下的片段 + 问题；每轮和每天上限、JSONL 账本、失败即关闭。
5. **执行前计划** — 5 字段计划、带状态和证据的步骤、本地步骤批量执行和 done-check。
6. **分级模型** — 日常用便宜的，强模型仅稀少使用；经探针验证的自动备用链。
7. **按需 skills** — 一行索引；正文仅在主题匹配时加载。

## 能力与指南地图

| 能力 | 状态 | 指南 |
|---|---|---|
| Go stdlib 架构，本地 0 tokens，模型最少 | 可用 | [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) |
| 作者其他仓库的技术，带致谢 | 可用 | [docs/tecnologias-del-autor.md](docs/tecnologias-del-autor.md) |
| 自有仓库整合到 Go（第 1 波） | 可用 | [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) |
| 通用技能：档案、年表、证据（0 tokens） | 可用 | [docs/habilidades-universales.md](docs/habilidades-universales.md) |
| 阶段 A/B：加固 + 本地工具（重复、表格、总账、GPS 照片、加密备份、doctor） | 下一稳定版经 `/update` | [docs/fase-a-b-blindaje-herramientas.md](docs/fase-a-b-blindaje-herramientas.md) |
| 田间工作：农场/Excel 记录、访问排程、差旅费（0 tokens） | 可用 | [docs/trabajo-de-campo.md](docs/trabajo-de-campo.md) |
| 本地互连图（desktop/Android） | 可用 | [docs/GRAPH_ENGINEERING.md](docs/GRAPH_ENGINEERING.md) |
| 小模型离线 + 无畏前沿 | 可用 | [docs/OFFLINE_AND_MODELS.md](docs/OFFLINE_AND_MODELS.md) |
| 按类别的辅助模型：定义、无 API 本地和实时价格 | 可用 | [docs/modelos-auxiliares.md](docs/modelos-auxiliares.md) · [docs/auxiliares-locales.md](docs/auxiliares-locales.md) |
| 安全 Binance Spot，默认只读 | 可用 | [docs/TRADING.md](docs/TRADING.md) |
| 通用交易与技术分析引擎（可选模块） | 可用，默认 paper/只读 | [docs/TRADING.md](docs/TRADING.md) |
| Chase Negocios：CPM/PERT、挣值、KPIs、Pareto/RFM、盈亏平衡（本地且免费） | 可用，0 tokens | [docs/negocios.md](docs/negocios.md) |
| Paper 分析交易：滚动相关、日历带、AR(p) 基线、带成本记录 | 可用，仅分析/paper | [docs/TRADING.md](docs/TRADING.md) |
| 连接器、MCP 和 CLI | 可用 | [docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md) |
| Binance/加密捐赠 | 活跃 | [支持 Chase](#支持-chase) · [.github/FUNDING.yml](.github/FUNDING.yml) |
| 手机诊断、活的对话线索和无自身审查的合法成人内容（0.06） | 可用 | [docs/version-0.06.md](docs/version-0.06.md) · [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md) |
| 版本历史 | 最新 | [CHANGELOG.md](CHANGELOG.md) |

## 背包里带什么

![120 个确定性工具](docs/assets/herramientas-120.svg)

- **无需学命令的自然语言**：搜索、读链接、记住、排程、创建项目或委托 Gemini，都用正常句子请求。`/update`、`/goal` 和 `/status` 存在，但非必需。
- **Go 预载工具**：计算器和转换——包括 arroba、咖啡 carga 和 fanegada——、财务、统计和农业多步链、**120 个确定性工具**主目录、通用套件和高级 Excel/PDF/仓库套件。全部本地，无 shell。
- **数据、格式和厚重的书**：带哥伦比亚数字的 CSV/TSV/JSON、办公软件、带 SHA-256 记录的转换、带逐页引用的 PDF——ToUnicode 映射，永不引用不可读文本——、EPUB 和 NotebookLM 式完整文件夹，带本地语义记忆和逐文档引用。
- **带引用的互联网**：用 [lectura-web-universal](https://github.com/iglm/lectura-web-universal) 无账户无 cookies 读公开链接、默认无密钥搜索、带来源 [1][2] 的综合，以及阻止虚构引用的关卡。天气、RSS 头条和官方 TRM 始终带来源和时间。
- **日常使用**：带 snooze 的提醒、笔记、清单和任务、带 `.ics` 导出的本地议程、文档、项目模式、**永不自行发送**的本地邮件、无 shell 的安全自动化和声明的语音笔记。
- **多样的连接器、MCP 和 CLI**：desktop、Android、Termux 和 Linux 中的单一注册表；说「连接器」，Chase 以 0 tokens 列出该设备上活跃的东西（[docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md)）。
- **安全 Binance Spot**：原生 Go stdlib 客户端，默认 testnet 和只读，提现在代码中被阻止；「saldo binance」、「precio binance BTCUSDT」和测试订单以 0 tokens（[docs/BINANCE.md](docs/BINANCE.md)）。
- **渠道**：CLI、原生 Android APK——聊天、Keystore 加密配置、手机上的西班牙语语音和 OCR——、带所有者批准配对的 Telegram、失败即关闭的 allowlist 和无 shell 的安全 cron。
- **`/goal`、规划器和提示改进器**：已规划的持久目标、带依赖和强制证据的计划引擎，以及 0 tokens 的请求自动翻译。好的规划节省数小时。
- **经 GemBridge 可选委托 Gemini**：契约 `chase-gembridge-v1`、带原子 lease 和 heartbeat 的委托、带证据和哈希的交付、Chase 中的机械验证。生产者 ≠ 验证者。[docs/contrato-chase-gembridge.md](docs/contrato-chase-gembridge.md)

![可选 GemBridge](docs/assets/gembridge-opcional.svg)

## 选择你的门：第 1 步短选择器

![Chase 在几扇门中选择提供者](docs/assets/proveedores-chase.webp)

Chase 说**兼容 OpenAI 的 Chat Completions**，所以你不被绑在单一 API 上。在 `chase setup` 和 Android **Configurar** 中从列表选择，Chase 填入基础 URL、密钥变量和初始模型——全部可编辑——：

**OpenRouter**（推荐）· Google Gemini · OpenAI · Groq · Together AI · DeepSeek · Mistral AI · xAI · **OmniRouter.app** · 本地 **9Router** · 本地 **OmniRoute** · LiteLLM Proxy · Ollama Cloud · 本地 Ollama · LM Studio · FreeLLM/freelm · llama.cpp · LocalAI · vLLM · Jan · GPT4All · 其他兼容 OpenAI 者。

Chase 建议 **OpenRouter**、各平台的**官方 API** 或你设备上的**本地模型**；不推荐灰色平台。已存在的兼容配置继续工作而不作为推荐出现。

```bash
CHASE_PROVIDER=openrouter
OPENROUTER_API_KEY=tu-clave

# o un gateway local corriendo en tu equipo:
CHASE_PROVIDER=9router
NINE_ROUTER_API_KEY=tu-clave
```

一个提供者的密钥永不被悄悄发送到另一个 host，换门也不会打开钱包：硬预算和账本照样做主。完整表格、同名异义解释和规则：[docs/proveedores.md](docs/proveedores.md)。

没有密钥，Chase 以确定性 + 记忆以 0 tokens 工作。密钥仅经环境或 Android Keystore，永不在仓库文件或聊天中；账本永不保存问题文本。

## 安装与第一次测试

> ⬆️ 一步安装命令在**最上方，[安装 Chase](#-安装-chase--一条命令)**。本节是详情和从代码编译。

![Chase 平台](docs/assets/plataformas-chase.svg)

Linux、macOS、Windows、Termux 和 Android APK：[docs/instalacion.md](docs/instalacion.md) · [docs/android.md](docs/android.md) · [docs/plataformas.md](docs/plataformas.md)——每个平台可期待什么，带诚实的 Android 限制而不强加于桌面——。

```bash
go build -o chase ./cmd/chase
./chase setup                  # configuración guiada, selector corto del Paso 1
./chase "¿qué hora es?"         # determinista, 0 tokens
./chase "convierte 2 cargas a kilos"
./chase "planifica: vender mi libro sin gastar tokens"
./chase -dry "¿cómo ahorro tokens?"   # muestra prompt y estimación
```

在 Telegram 中，无需学命令：

```text
lee la carpeta /ruta/de/mis/libros
busca fertilización en café en mi carpeta
recuérdame mañana a las 7 buscar el precio del café
/goal vender mi libro sin gastar tokens
/update
```

## 仓库结构

```
cmd/chase/     CLI y servicios (Telegram, scheduler)
internal/      110 paquetes: router, tools, memory, plan, goal,
               budget, model, library, pdfread, datatable,
               delegate, gembridge, telegram, updater…
android/       APK nativo; el mismo binario Go va como libchase.so
docs/          documentación bilingüe ES/EN con imágenes y diagramas
benchmarks/    arnés y datos crudos reproducibles
examples/      cerebro de ejemplo ficticio
deploy/        unidades systemd de ejemplo
scripts/       instaladores de una línea
```

Go 1.23，标准库；唯一依赖：`github.com/iglm/lectura-web-universal`，自有的网页阅读引擎。无任意 shell、无会话 cookies、无可下载插件、anti-SSRF、失败即关闭的 allowlist 和 0600 权限的原子状态。完整加固：[docs/endurecimiento.md](docs/endurecimiento.md) · [docs/blindaje-integral-chase-go.md](docs/blindaje-integral-chase-go.md)。

## 作者其他仓库的技术

Chase 汇集 **Lucas Mateo Tabares Franco** 在他其他仓库中创建的技术，适配到 Go 和单一二进制：[lectura-web-universal](https://github.com/iglm/lectura-web-universal) 作为唯一依赖、自有 [turbovec-companion](https://github.com/iglm/turbovec-companion) 在语义记忆中、无账户的 X/Facebook companions、经 [gembridge-companion-go](https://github.com/iglm/gembridge-companion-go) 的可选委托，以及公开的连续性与研究方法。私有大脑不进入；公开的仅方法。带致谢、许可证、什么已整合、什么可选、以及作者改进 companion 时 Chase 如何更新的规范地图：[docs/tecnologias-del-autor.md](docs/tecnologias-del-autor.md)。第 1 波整合地图（哪个 Go 仓库已住在 Chase 中、什么是重新实现、什么可选、什么尚不宣称）：[docs/integracion-repos-go.md](docs/integracion-repos-go.md)。大脑互连图，本地且 0 tokens（desktop、Android 和 `chase graph`）：[docs/grafo-interconexiones.md](docs/grafo-interconexiones.md)。

## 极小离线模型与无畏前沿

因为 Chase 花极少 tokens，一个没有智能体技能的极小本地模型可以带它**离线**——Chase 是智能体：本地工具优先、上下文裁剪的微任务、严格契约、清理和一次修复——而**前沿**模型无畏地、稀少地、最小上下文地使用。**真正测试了 6 个 360M 到 3B、上下文 2048 的模型**（每模型的 RAM、磁盘、tokens 和结果）：2 GB RAM → Qwen2.5-0.5B，4 GB 或更多 → Qwen2.5-1.5B（Apache-2.0，自由商业使用中测试的最大者；3B 因仅研究许可证被撤下）。配方、`tiny`/`frontier` 配置和诚实限制：[docs/modelos-pequenos-offline-frontera.md](docs/modelos-pequenos-offline-frontera.md)。

## Chase 生态系统：哪个仓库做什么

| 部件 | 是什么 | 链接 |
|---|---|---|
| **Chase**（本仓库） | 智能体：单一 Go 二进制、Markdown 大脑、本地之手、模型仅在必要时 | [iglm/chase](https://github.com/iglm/chase) · [展厅](https://chase.lucasmateo.cloud) |
| **ChaseOS** | 启动外壳：今天 Alpine USB，明天原生 Rust 内核；不把智能体逻辑放进启动 | [iglm/chase-os](https://github.com/iglm/chase-os) |
| **lectura-web-universal** | 唯一 Go 依赖：无账户无 cookies 读公开链接 | [iglm/lectura-web-universal](https://github.com/iglm/lectura-web-universal) |
| **GemBridge**（可选） | 带 Gemini 的大委托外部之手；没有它 Chase 完整 | [docs/gembridge.md](docs/gembridge.md) |
| **教程视频** | 按学习顺序的 30 个带练习视频 | [docs/videos-tutoriales.md](docs/videos-tutoriales.md) |
| **有判断的区块链** | 签名哈希链、did:key 身份、免费 Bitcoin 锚定、ERC-8004 和 x402；链上无 token 无个人数据 | [docs/blockchain.md](docs/blockchain.md) |

## 不依赖任何人的本地模型

Chase 用其经 SHA-256 验证的自有引擎**自己下载并使用**适合你 RAM 的本地模型：无需手动安装 Ollama 或任何程序。在终端、desktop 和 Telegram 中一样，用自然语言：

| 你的 RAM | 推荐模型 | 如何 |
|---|---|---|
| 少于 2 GB | 便宜 API 或确定性 0 tokens 模式 | `chase setup` |
| 2 GB | Qwen2.5 0.5B（Apache-2.0） | 说「descárgalo」或 `chase modelo-local` |
| 4 GB 或更多 | Qwen2.5 1.5B（Apache-2.0） | 说「descárgalo」或 `chase modelo-local` |

详情、可选引擎和限制：[docs/modelo-local-segun-hardware.md](docs/modelo-local-segun-hardware.md) · [docs/OFFLINE_AND_MODELS.md](docs/OFFLINE_AND_MODELS.md)。

## 前端、连接器和 MCP

`chase desktop` 是带接线按钮的完整界面：主聊天和平行聊天、可从界面本身包含的连接器和 MCP 服务器、图、笔记和设置。指南：[docs/desktop-chats.md](docs/desktop-chats.md) · [docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md)。

## 状态与诚实限制

完整可验证的照片：[docs/ESTADO.md](docs/ESTADO.md) · 架构：[docs/arquitectura.md](docs/arquitectura.md) · 工具：[docs/herramientas-locales.md](docs/herramientas-locales.md)。

没有自有主题过滤器或说教：任何主题都流向你选择的模型；自有限制仅是操作性的（秘密、破坏性/后果性事项的确认、anti-SSRF、无隐藏 shell），提供者/模型拒绝的东西被声明为它的决定，不加伪装：[docs/sin-filtros-propios.md](docs/sin-filtros-propios.md)。

声明的待办，不伪装：用于真实发送的自有 号码、所有者真实手机上的语音/OCR 测试、已设计但未构建的 iPhone——需要 Mac/Xcode——、用本地密钥签名的 APK——非 Play Store；Chase 不依赖任何商店——和 14 天真实节省测量以确认年度预测。仓库修剪审计：[docs/auditoria-poda-repo.md](docs/auditoria-poda-repo.md)。

## 支持 Chase

Chase 在 MIT 许可证下免费且开源，并将一直如此。如果它对你有用并想支持其开发，可以通过下方渠道自愿捐赠。捐赠不是使用条件，不购买功能或支持，也不改变许可证。

- **Binance Pay ID（Binance UID）：** `73300140`

<details>
<summary>加密货币捐赠</summary>

- **USDT（BEP20 / BNB Smart Chain 网络）：** `0x21a82b85832c9bd69f09481ade36322aff25d125`
- **BTC（Bitcoin 网络）：** `16QGQmpUQBnkSLtwcQQk8oYvLP9Er6EJQT`
- **TRX（Tron / TRC20 网络）：** `TT3zts896npdPcZgv8wTtJRQV7TJzSxaxv`

发送加密货币前，始终在本节验证网络和完整地址：发送到错误网络可能使资金丢失。对于 USDT 仅使用上方指明的 BEP20 网络，对于 TRX 仅使用 Tron（TRC20）网络；Binance 中 TRX 最低存款：超过 0,99 TRX。

</details>

PayPal 将在存在确认的公开 `paypal.me` 链接时激活；出于隐私不公布任何个人邮箱。

---

<div align="center">

**Chase 不想成为说话最多的智能体。它想成为每个 token 做最多工作的智能体。**

🐶 *小巧、忠诚、始终警觉——不过度花费。*

</div>


**0.26:** Excel real `.xlsx` (hojas y fórmulas vivas, adjunto en Telegram), `/api` selector numerado de proveedor con opción local recomendada y auxiliares locales, fallback ante error 400/plazo, latidos solo en misión larga, cierre «no» y voz con reintento. [docs/version-0.26.md](docs/version-0.26.md).
