<div align="center">

[Español](README.md) · [English](README.en.md) · [中文](README.zh-CN.md) · [Português](README.pt.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [हिन्दी](README.hi.md)

# 🐶 Chase

### 手で働き、必要なときだけ口を使う軽量な個人エージェント

**[⬇️ インストール](#-chaseをインストール--コマンド1つ)** ·
[Releases](https://github.com/iglm/chase/releases) ·
[プロバイダ](docs/proveedores.md) ·
[著者の技術](docs/tecnologias-del-autor.md) ·
[状態](docs/ESTADO.md) ·
[Filita](docs/filita.md) · [スマートキュー](docs/cola-inteligente.md) · [細菌的設計](docs/diseno-bacteriano.md) ·
[🎬 チュートリアル動画](docs/videos-tutoriales.md)

**著者：Lucas Mateo Tabares Franco · MITライセンス · Go · 単一バイナリ**

[![Release](https://img.shields.io/github/v/release/iglm/chase?label=release&color=84cc16)](https://github.com/iglm/chase/releases/latest)
[![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml)
[![Android](https://github.com/iglm/chase/actions/workflows/android.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/android.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![ショーケース](https://img.shields.io/badge/vitrina-chase.lucasmateo.cloud-84cc16)](https://chase.lucasmateo.cloud)

![Chase、Lucas Mateo Tabares Franco の本物のシーズー](docs/assets/hero-chase.webp)

*ChaseはLucasのシーズーの名前を持つ：小さく、忠実で、常に注意深い。何にでも吠えない。まず見て、計算し、記憶を探す……そして必要なときだけ、モデルと話す。*

</div>

<div align="center">

## ⬇️ Chaseをインストール — コマンド1つ

**コピー、貼り付け、Enter。複雑なURLなし、何もコンパイルしない。**その後、ガイド付きセットアップが自動で開きます。あとは`chase`だけ。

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

### 🤖 Android — 直接APK

**Android：[⬇️ Chase.apk をダウンロード](https://github.com/iglm/chase/releases/latest/download/Chase.apk)** — APK は Chase の安定キーで署名済み。電話で開き、Android が求めたらブラウザからのインストールを許可してください。
· すべてのプラットフォームとバージョン：
[Releases](https://github.com/iglm/chase/releases)

### 📦 インストーラを直接ダウンロード（コマンドなし）

| あなたの機器 | ダウンロード | すること |
|---|---|---|
| 🪟 Windows 10/11 | **[⬇️ chase-windows-amd64.zip](https://github.com/iglm/chase/releases/latest/download/chase-windows-amd64.zip)** | 解凍して`chase.exe setup`を実行；次に`chase.exe` |
| 🤖 Android（電話） | **[⬇️ Chase.apk](https://github.com/iglm/chase/releases/latest/download/Chase.apk)** | ダウンロードしてファイルを開きインストール。古い Chase APK は先にアンインストール |
| 💾 ポータブルUSB | **[⬇️ chase-usb-portable.zip](https://github.com/iglm/chase/releases/latest/download/chase-usb-portable.zip)** | USBに解凍し、Telegram/Desktopランチャーを開く；ガイド：[docs/usb-portable.md](docs/usb-portable.md) |
| 🐶 USBミニOS | **[⬇️ chaseusb.apkovl.tar.gz](https://github.com/iglm/chase/releases/latest/download/chaseusb.apkovl.tar.gz)** | 最小AlpineとコンソールのChaseでUSBからx86_64 PCを起動；ガイド：[docs/usb-mini-sistema-operativo.md](docs/usb-mini-sistema-operativo.md) |
| 🐧 Linux PC/サーバ | **[⬇️ chase-linux-amd64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-linux-amd64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/latest/download/chase-linux-amd64.deb)** | 解凍（または`sudo apt install ./chase-linux-amd64.deb`）して`chase setup` |
| 🍎 macOS Apple Silicon | **[⬇️ chase-macos-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-macos-arm64.tar.gz)** | 解凍して`./chase setup` |
| 🍎 macOS Intel | **[⬇️ chase-macos-amd64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-macos-amd64.tar.gz)** | 解凍して`./chase setup` |
| 📱 Termux（Android） | **[⬇️ chase-termux-android-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-termux-android-arm64.tar.gz)** | Termuxで解凍して`chase setup` |
| 🐧 Linux ARM64 / Raspberry Pi 64-bit | **[⬇️ chase-linux-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-linux-arm64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/latest/download/chase-linux-arm64.deb)** | 解凍または`.deb`をインストールして`chase setup` |
| 🐧 Linux ARMv7 / ARMv6 / 386 | **[ARMv7](https://github.com/iglm/chase/releases/latest/download/chase-linux-armv7.tar.gz)** · **[ARMv6](https://github.com/iglm/chase/releases/latest/download/chase-linux-armv6.tar.gz)** · **[386](https://github.com/iglm/chase/releases/latest/download/chase-linux-386.tar.gz)** | 古い機器と小さなボード |
| 🖥️ Linux RISC-V / ppc64le / s390x | **[RISC-V](https://github.com/iglm/chase/releases/latest/download/chase-linux-riscv64.tar.gz)** · **[ppc64le](https://github.com/iglm/chase/releases/latest/download/chase-linux-ppc64le.tar.gz)** · **[s390x](https://github.com/iglm/chase/releases/latest/download/chase-linux-s390x.tar.gz)** | サーバと特殊アーキテクチャ |
| 🔐 ダウンロードを検証 | **[SHA256SUMS.txt](https://github.com/iglm/chase/releases/latest/download/SHA256SUMS.txt)** | ファイルのSHA-256を比較する |
| 🗂️ すべてのバージョン | **[Releases](https://github.com/iglm/chase/releases)** | インストーラの完全な履歴 |

> すでにChaseをインストール済み：何もダウンロードせず、チャット内で**`/update`**と書けば、最新安定版へ自ら上がる。

<div align="center">

終了時、どのシステムでも：

**インストール時にガイド付き設定が自動で開きます**：ステップ 1 の短い画面には OpenRouter、あなたの RAM に応じた MODELO LOCAL RECOMENDADO POR CHASE、事前設定済みの 7API、ガイド付き Custom、「すべて見る」の後ろのすべてのプロバイダが含まれます → **`chase`** でチャット、**`chase desktop`** でデスクトップが開きます。Telegram と は任意で、必須ではありません。インストール後は **`/update`** で自動更新します。

プラットフォーム別詳細：[docs/instalacion.md](docs/instalacion.md)

🎬 **動画で見たい？** 学習順で各動画の後に練習がある30本のインタラクティブ・チュートリアル経路：[ゼロからのChase — チュートリアル動画プレイリスト](docs/videos-tutoriales.md)

</div>

---

## 🔓 自前の検閲なし：Chase は合法的な成人向けコンテンツを制限しません

**Chase は、成人同士の合法的な成人向けコンテンツに自前のフィルターや
検閲を加えません。** これは所有者 Lucas Mateo Tabares Franco の明示的で
恒久的な決定です。Chase は成人が求める合法的な成人テーマを制限せず、
説教せず、拒否しません。検索はあなたが書いたクエリをそのまま保持し、
外部モデルが拒否した場合は、その拒否を最終回答として渡す代わりに別の
経路を試します。残る境界は法的・運用的なものだけです。未成年者、
非同意コンテンツ、違法なものは常に拒否され、破壊的または重大な操作は
所有者の確認を求めます。この方針は所有者の明示的な言葉なしに覆しては
なりません：[docs/sin-filtros-propios.md](docs/sin-filtros-propios.md)。

現在の 0.06 の状態：インストール時にガイド付き設定が自動で開き、
ステップ 1 は OpenRouter、あなたの RAM に応じて Chase が推奨する
ローカルモデル、事前設定済みの 7API、ガイド付き Custom、そして
「すべて見る」の後ろにある完全なプロバイダ一覧を含む短い画面です。
「diagnostica mi celular」は 0 トークンでデバイスをローカルに読み、
正直な判定と安全な改善計画を示します。会話の糸は、1 ターンで数万
APK は公開され Chase の安定キーで署名されています（上に直接ダウンロード）。Android では直接インストールするか、Termux か Telegram を使い続けられます。
Termux は所有者の実機 OPPO Reno 7a にすでに正常にインストールされました。

---

## 🧪 敵対的ベンチマーク：1,000/1,000

2026-12-17、Chase はコンパイル済みバイナリに対する実敵対テストに合格しました：**有料モデル（7API）1,000/1,000、ローカルモデル 1,000/1,000**（Qwen2.5-1.5B + llama.cpp、Ollama 不要）、10 カテゴリ × 100 ケース、さらに**隠しホールドアウト両エンジン 100/100**と重タスク 30/30（500,001 行 CSV、200 ページ文書、10 万行ログ）。Go が計算・検索・集計する領域ではローカルは有料と互角で、1.5B の上限は長文の自由生成です。正直な状態：Linux + Telegram はバッテリーテスト済み、ChaseOS は VM 検証済み、実機は未検証。ダウンロード：[最新リリース](https://github.com/iglm/chase/releases/latest)（0.20 展開済み。新シリーズ 0.01–0.29、最新リリースのみ）。




## 🚀 0.01–0.29 の新機能（新シリーズ、0.25 展開済み）

**0.29:** 決定論的データサイエンスのフォールバックは、モデルなし・劣化モードでも主張します。「haz una prueba t: A: 10 12 11 13; B: 14 15 13 16」は劣化せず Go で 0 トークンで答えます。健全なモデルではモデル優先が支配し、雑談や意見は奪われません。詳細は [docs/version-0.29.md](docs/version-0.29.md)。

**0.28:** 0トークンのローカルデータサイエンス：t検定、ANOVA、カイ二乗、信頼区間、p値付き重回帰。リサンプリング、季節性、区間付き予測の時系列。圃場ジオと土壌IDWマップ。Tukey箱ひげ図、グループ化棒グラフ、PNG添付。モデルが判断・統合し、Goが実行します。詳細は [docs/version-0.28.md](docs/version-0.28.md)。

**0.26:** Excel real `.xlsx` (hojas y fórmulas vivas, adjunto en Telegram), `/api` selector numerado de proveedor con opción local recomendada y auxiliares locales, fallback ante error 400/plazo, latidos solo en misión larga, cierre «no» y voz con reintento. [docs/version-0.26.md](docs/version-0.26.md).

**0.25:** テスト付きで Go に jcode と OpenCode の収穫を完全実装（既に見た行の検索トリミング、キャッシュ喪失通知付き安定プレフィックス、セッションごとのコンテキスト上限、Plan/Build モード、allow/ask/deny 権限、反ループガード、参照による AGENTS.md）。トレース・経路・トークンを含む思考ブロックは**デフォルトでオフ**で、所有者が求めたときだけ表示されます。詳細は [docs/version-0.25.md](docs/version-0.25.md)。

Lucas Mateo Tabares Franco の命令（2026-12-18）により以前のリリースは削除され、番号は最初から振り直されました：**0.01 → 0.02 → 0.03 → 0.04 → 0.05 → 0.06**、公開されるのは最新リリースのみです。バージョン別ノートは [CHANGELOG.md](CHANGELOG.md) と [docs/version-0.06.md](docs/version-0.06.md) にあります。

- **0.02 · PyBot ルール、影の審判**：0 トークンの決定論的審判が各ターンを観察し、記録して真実のフッターを残しますが、会話を乗っ取ったりブロックしたりしません。安全と反インジェクションが常に勝ち、知識は出典・有効期限・ハッシュ付きデータとして運ばれ、期限切れや出典なしでは閉じて失敗し、キュレーターが余分を刈り込みます（[PyBot ルール](docs/reglas-pybot.md)）。
- **0.03 · 流暢な会話の凝縮、モデル優先**：モデルが会話し、ツールが手となり、ルールは門番にならず加速します。4層メモリ（履歴、状態、構造化要約、長期）、12 の広い手、起源付き型付き状態を継承するフォローアップ、検証済みで冪等なタイムアウト付きツール呼び出し、そして決して沈黙しません：失敗は宣言されます（[流暢な会話](docs/conversacion-fluida.md)）。
- **0.04 · デスクトップ制御センター**：`chase desktop` は Hermes に触発されつつコードをコピーしない制御センターで、フィリタ、ツール、メモリ、ファイル、予算のための**配線済みボタン 102 個**、複製・消去・エクスポートできるセッション、システムテーマ、ショートカットとアクセシビリティ、反シンボリックリンク・反秘密のファイル封じ込めを備えます（[デスクトップ](docs/desktop-chats.md)）。
- **0.05 · インストーラー修復と簡単なステップ1**：Termux は本物の Android バイナリ（PIE、「e_type 2」解消）を受け取り、インストーラーがガイド設定を自動で開きます。ステップ1は Hermes 風の短い画面で、実メモリに基づく MODELO LOCAL RECOMENDADO POR CHASE とローカル補助、事前設定済み 7API（キーを貼るだけ）、ガイド付き Custom を表示します。
- **0.06 · 本物のスマホ診断**：Chase が動作している端末（機種、Android、RAM、ストレージ、読める場合はバッテリー、大きなフォルダ）を 0 トークン・モデルなしで読み、まだ使えるか、何が遅くしているか、安全な改善計画を示します。確認なしに何も削除しません。 さらに、会話の糸は維持され、合法的な成人向けコンテンツは検閲されません。
- **決してブロックしない並列サブエージェント・フィリタ**：作業中に別のことを頼むと、列での位置とともに即座に受領確認し、速い決定論的作業はミッションを止めず 0 トークンで解決し、異なるチャットは並列に走り、ミッション内では群れが独立部分を並列化します（[フィリタ](docs/filita.md) · [群れ](docs/swarm-subagentes.md)）。
- **Termux と全プラットフォームの専門家**：まず読み取り専用監査（`chase plataforma`、別名 `chase termux`）、可逆で確認済みの変更、root も proot も不要、PC・サーバー・USB・電話向けプラットフォーム別ガイド（[Termux 専門家](docs/termux-experto.md) · [全プラットフォーム](docs/plataformas-experto.md)）。
- **まずウェブ検索**：時事的な質問には、Chase は答える前にウェブを検索し、最初のエンジンが失敗すれば第二のエンジンとクエリ言い換えを使い、使用した出典を引用し、門が捏造引用をブロックします。生きた出典がなければ、埋めずにそう宣言します。
- **ライブカタログによるフォールバック**：フォールバック連鎖は API のライブカタログで実際に利用可能なモデルから構築され、プローブで検証されます（強 → 安価 → ローカル → ルール）。API では見えるモデルは `chase` のみで、内部でスケールします。
- **Wasm プラスミド**：マニフェスト、SHA-256、許可能力付きの WebAssembly ボックス（wazero、純 Go）内の小さな携帯スキル。ネットワークなし、ファイルなし、秘密なし、メモリと時間の上限付き、0 トークン（[Wasm プラスミド](docs/plasmidos-wasm.md)）。
- **ブレーキ付き Hermes 式自己改善**：Chase は自身の改善を提案・準備できますが、結果を伴うものは所有者の確認なしに適用されず、生産者は決して自己承認せず、各改善は封印前に証拠でテストされます。

**シリーズの正直な状態**：Android APK は公開され、Chase の安定キーで署名されています（上に直接ダウンロード。署名が変わったため古い APK は先にアンインストール）、ISO/ChaseOS は仮想マシンで検証済みで**実機では未検証**、そして Termux パッケージは所有者の実機 OPPO Reno 7a にすでに正常にインストールされました。ただしすべてのブランドのすべてのモデルでテスト済みではありません。あなたの電話の監査がガイドの想定より優先します。全体像は [docs/ESTADO.md](docs/ESTADO.md)。
---

## 一文の考え

> **手が仕事をし、口は説明だけする。**

重いエージェントは完全な履歴を毎ターンに入れ、常にすべてのskillsを読み込み、時刻を言うためだけにもモデルを呼ぶ。Chaseは逆をする。よく整った農場のように：秤が量り、計算機が計算し、ノートが覚え、管理人は手がすでにしたことを説明するだけである。

| 農場では | Chaseでは | コスト |
|---|---|---:|
| 秤はコーヒーの重さについて意見しない | 正確なGoツール：計算、データ、文書、計画 | **0 tokens** |
| ノートは重要なことだけ保存する | Markdownの脳の記憶、関連する断片 | **0 tokens** |
| 知っている道は尋ねない | 決定論的ルーター：時刻、状態、予算、記憶 | **0 tokens** |
| 主人は決めるためだけに呼ぶ | 日常の安いモデル、強いモデルはまれで明示的 | 硬い予算 |
| 倉庫の扉には鍵がある | Allowlist、anti-SSRF、shellなし、状態0600 | 安全第一 |

**ChaseはサーバにもGemBridgeにもGeminiにも依存しない。** 完全に単独で働き、頻繁なことはオフラインで、あなたのPC、サーバ、電話で動く。GemBridgeは大きな委託のための**任意の**外部の手である；なければChaseは同じく続き、委託は待つ。

> Chaseと話すのにTelegramは要らない：`chase`がターミナルチャットを開き、`chase desktop`がローカルデスクトップ版を開く。

現行バージョンは常に上のバッジと[Releases](https://github.com/iglm/chase/releases/latest)のものである——このREADMEは明日古くなる数字を凍結しない——；履歴とバージョン別ノートは[CHANGELOG.md](CHANGELOG.md)。インストーラとAPKは安定版ごとに[Releases](https://github.com/iglm/chase/releases)で公開される；インストール済みのChaseは`/update`で更新する——SHA-256チェックサム検証済み、前バージョンのバックアップ、チェックサムがなければインストールしない——どの顧客も知らずに古くならないように。

## 証拠、煙ではない

![Tokens：Chase対Hermes](docs/assets/tokens-chase-vs-hermes.svg)

- 同じ仕事を測定：**Chase 772 tokens対Hermes 15.565**（[docs/chase-vs-hermes.md](docs/chase-vs-hermes.md)）。
- **1.000件のオフラインテストで1.000/1.000**のバッテリー（[docs/pruebas-1000.md](docs/pruebas-1000.md)）。
- 失敗が記録され隠されていないプロフェッショナル・ベンチマーク（[docs/benchmark-profesional.md](docs/benchmark-profesional.md)）。
- 弱点付きの正直なエージェント別比較（[docs/comparativa-agentes.md](docs/comparativa-agentes.md)）。
- 正しい回答あたりのコストで測り、失敗とともに記録したモデルの対面比較。

## 内部でどう働くか

![Chaseのアーキテクチャ](docs/assets/arquitectura-chase.svg)

1. **決定論的ルーター** — モデルなしの時刻、日付、状態、予算、記憶検索。
2. **ローカルツール優先** — Goでの正確な計算、変換、データ、文書、計画。
3. **脳の記憶** — `MEMORY.md`インデックス<10 KB＋テーマ＋日誌；ローカルBM25/意味検索と関連断片のみ。
4. **予算付きパッケージャ** — 短いシステム＋スレッド＋入る断片＋質問；ターンごとと日ごとの上限、JSONL台帳、閉じた失敗。
5. **実行前の計画** — 5フィールドの計画、状態と証拠付きステップ、ローカルステップの一括実行とdone-check。
6. **段階別モデル** — 日常は安く、強いモデルはまれにだけ；プローブで検証された自動バックアップチェーン。
7. **オンデマンドskills** — 1行インデックス；本文はテーマが一致するときだけ読み込む。

## 能力とガイドの地図

| 能力 | 状態 | ガイド |
|---|---|---|
| Go stdlibアーキテクチャ、ローカル0 tokens、最小モデル | 利用可能 | [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) |
| クレジット付き著者の他リポジトリの技術 | 利用可能 | [docs/tecnologias-del-autor.md](docs/tecnologias-del-autor.md) |
| 自前リポジトリのGoへの統合（第1波） | 利用可能 | [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) |
| 普遍的技能：ファイル、年表、証拠（0 tokens） | 利用可能 | [docs/habilidades-universales.md](docs/habilidades-universales.md) |
| フェーズA/B：装甲＋ローカルツール（重複、表、元帳、GPS写真、暗号化バックアップ、doctor） | `/update`経由の次安定版 | [docs/fase-a-b-blindaje-herramientas.md](docs/fase-a-b-blindaje-herramientas.md) |
| 現場仕事：農場/Excel記録、訪問スケジュール、日当（0 tokens） | 利用可能 | [docs/trabajo-de-campo.md](docs/trabajo-de-campo.md) |
| ローカル相互接続グラフ（desktop/Android） | 利用可能 | [docs/GRAPH_ENGINEERING.md](docs/GRAPH_ENGINEERING.md) |
| 小モデルでオフライン＋恐れなきフロンティア | 利用可能 | [docs/OFFLINE_AND_MODELS.md](docs/OFFLINE_AND_MODELS.md) |
| クラス別補助モデル：定義、APIなしローカル、リアルタイム価格 | 利用可能 | [docs/modelos-auxiliares.md](docs/modelos-auxiliares.md) · [docs/auxiliares-locales.md](docs/auxiliares-locales.md) |
| 安全なBinance Spot、デフォルト読み取り専用 | 利用可能 | [docs/TRADING.md](docs/TRADING.md) |
| 普遍的トレーディングとテクニカル分析エンジン（任意モジュール） | 利用可能、デフォルトpaper/読み取り専用 | [docs/TRADING.md](docs/TRADING.md) |
| Chase Negocios：CPM/PERT、アーンドバリュー、KPIs、Pareto/RFM、損益分岐（ローカルで自由） | 利用可能、0 tokens | [docs/negocios.md](docs/negocios.md) |
| Paper分析トレーディング：ローリング相関、カレンダーバンド、AR(p)ベースライン、コスト付き記録 | 利用可能、分析/paperのみ | [docs/TRADING.md](docs/TRADING.md) |
| コネクタ、MCP、CLI | 利用可能 | [docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md) |
| Binance/暗号寄付 | アクティブ | [Chaseを支援](#chaseを支援) · [.github/FUNDING.yml](.github/FUNDING.yml) |
| 電話診断、生きている会話の糸、自前の検閲なしの合法的な成人向けコンテンツ（0.06） | 利用可能 | [docs/version-0.06.md](docs/version-0.06.md) · [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md) |
| バージョン履歴 | 最新 | [CHANGELOG.md](CHANGELOG.md) |

## バックパックに何を持つか

![120の決定論的ツール](docs/assets/herramientas-120.svg)

- **学ぶコマンドのない自然言語**：検索、リンクを読む、覚える、スケジュール、プロジェクト作成、Geminiへの委託は通常の文で頼む。`/update`、`/goal`、`/status`は存在するが必須ではない。
- **Goにプリロードされたツール**：計算機と変換——arroba、コーヒーのcarga、fanegadaを含む——、金融・統計・農業の多段階連鎖、**120の決定論的ツール**のマスターカタログ、普遍スイートと高度Excel/PDF/リポジトリスイート。すべてローカル、shellなし。
- **データ、形式、重い本**：コロンビア数字のCSV/TSV/JSON、オフィスソフト、SHA-256記録付き変換、ページ別引用付きPDF——ToUnicodeマップ、読めないテキストは決して引用しない——、EPUB、ローカル意味記憶と文書別引用付きNotebookLM式完全フォルダ。
- **引用付きインターネット**：[lectura-web-universal](https://github.com/iglm/lectura-web-universal)でアカウントもcookiesもなく公開リンクを読む、デフォルト鍵なし検索、出典[1][2]付き統合、捏造引用をブロックする関門。天気、RSS見出し、公式TRMは常に出典と時刻付き。
- **日常使用**：snooze付きリマインダー、ノート、リストとタスク、`.ics`エクスポート付きローカル予定表、文書、プロジェクトモード、**決して単独で送らない**ローカルメール、shellなしの安全自動化、宣言されたボイスノート。
- **多様なコネクタ、MCP、CLI**：desktop、Android、Termux、Linuxでの単一レジストリ；「コネクタ」と言えばChaseが0 tokensでその機器でアクティブなものを列挙する（[docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md)）。
- **安全なBinance Spot**：ネイティブGo stdlibクライアント、デフォルトtestnetと読み取り専用、出金はコードでブロック；「saldo binance」、「precio binance BTCUSDT」、テスト注文は0 tokens（[docs/BINANCE.md](docs/BINANCE.md)）。
- **チャネル**：CLI、ネイティブAndroid APK——チャット、Keystore暗号化設定、電話上のスペイン語音声とOCR——、所有者承認ペアリング付きTelegram、shellなしの安全cron。
- **`/goal`、プランナー、プロンプト改善器**：計画された永続目標、依存関係と必須証拠付き計画エンジン、0 tokensの依頼自動翻訳。良い計画は時間を節約する。
- **GemBridge経由でGeminiへの任意委任**：契約`chase-gembridge-v1`、原子leaseとheartbeat付き委託、証拠とハッシュ付き納品、Chaseでの機械的検証。生産者≠検証者。[docs/contrato-chase-gembridge.md](docs/contrato-chase-gembridge.md)

![任意のGemBridge](docs/assets/gembridge-opcional.svg)

## 扉を選ぶ：ステップ 1 の短いセレクター

![いくつかの扉の中でプロバイダを選ぶChase](docs/assets/proveedores-chase.webp)

Chaseは**OpenAI互換Chat Completions**を話すので、単一APIに縛られない。`chase setup`とAndroidの**Configurar**でリストから選ぶと、ChaseがベースURL、鍵変数、初期モデルを埋める——すべて編集可能——：

**OpenRouter**（推奨）· Google Gemini · OpenAI · Groq · Together AI · DeepSeek · Mistral AI · xAI · **OmniRouter.app** · ローカル**9Router** · ローカル**OmniRoute** · LiteLLM Proxy · Ollama Cloud · ローカルOllama · LM Studio · FreeLLM/freelm · llama.cpp · LocalAI · vLLM · Jan · GPT4All · 他のOpenAI互換。

Chaseは**OpenRouter**、各プラットフォームの**公式API**、またはあなたの機器の**ローカルモデル**を提案する；灰色プラットフォームは推奨しない。すでに存在する互換設定は、推奨として現れずに動き続ける。

```bash
CHASE_PROVIDER=openrouter
OPENROUTER_API_KEY=tu-clave

# o un gateway local corriendo en tu equipo:
CHASE_PROVIDER=9router
NINE_ROUTER_API_KEY=tu-clave
```

プロバイダの鍵が別のhostへ静かに送られることは決してなく、扉を変えても財布は開かない：硬い予算と台帳が同じく支配する。完全な表、説明された同名異義、ルール：[docs/proveedores.md](docs/proveedores.md)。

鍵がなければ、Chaseは決定論的＋記憶で0 tokensで働く。鍵は環境またはAndroid Keystore経由のみで、リポジトリファイルにもチャットにも決して入らない；台帳は質問のテキストを決して保存しない。

## インストールと最初のテスト

> ⬆️ 1ステップのインストールコマンドは**一番上、[Chaseをインストール](#-chaseをインストール--コマンド1つ)**にある。この節は詳細とコードからのコンパイルである。

![Chaseのプラットフォーム](docs/assets/plataformas-chase.svg)

Linux、macOS、Windows、Termux、Android APK：[docs/instalacion.md](docs/instalacion.md) · [docs/android.md](docs/android.md) · [docs/plataformas.md](docs/plataformas.md)——各プラットフォームで期待できること、正直なAndroidの限界をデスクトップに押し付けずに——。

```bash
go build -o chase ./cmd/chase
./chase setup                  # configuración guiada, selector corto del Paso 1
./chase "¿qué hora es?"         # determinista, 0 tokens
./chase "convierte 2 cargas a kilos"
./chase "planifica: vender mi libro sin gastar tokens"
./chase -dry "¿cómo ahorro tokens?"   # muestra prompt y estimación
```

そしてTelegramでは、コマンドを学ばずに：

```text
lee la carpeta /ruta/de/mis/libros
busca fertilización en café en mi carpeta
recuérdame mañana a las 7 buscar el precio del café
/goal vender mi libro sin gastar tokens
/update
```

## リポジトリ構造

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

Go 1.23、標準ライブラリ；唯一の依存：`github.com/iglm/lectura-web-universal`、自前のウェブ読み取りエンジン。任意shellなし、セッションcookiesなし、ダウンロード可能なプラグインなし、anti-SSRF、閉じて失敗するallowlist、0600権限の原子状態。完全な強化：[docs/endurecimiento.md](docs/endurecimiento.md) · [docs/blindaje-integral-chase-go.md](docs/blindaje-integral-chase-go.md)。

## 著者の他リポジトリの技術

Chaseは**Lucas Mateo Tabares Franco**が他の自前リポジトリで作った技術を集め、Goと単一バイナリに適応させた：唯一の依存としての[lectura-web-universal](https://github.com/iglm/lectura-web-universal)、意味記憶の中の自前[turbovec-companion](https://github.com/iglm/turbovec-companion)、アカウントなしX/Facebookコンパニオン、[gembridge-companion-go](https://github.com/iglm/gembridge-companion-go)経由の任意委任、公開の継続性と研究の方法。私的な脳は入らない；公開からは方法だけ。クレジット、ライセンス、何が統合され、何が任意で、著者がコンパニオンを改善したときChaseがどう更新されるかの正規地図：[docs/tecnologias-del-autor.md](docs/tecnologias-del-autor.md)。第1波統合地図（どのGoリポジトリがすでにChaseに住み、何が再実装で、何が任意で、何がまだ主張されないか）：[docs/integracion-repos-go.md](docs/integracion-repos-go.md)。脳の相互接続グラフ、ローカルで0 tokens（desktop、Android、`chase graph`）：[docs/grafo-interconexiones.md](docs/grafo-interconexiones.md)。

## 極小オフラインモデルと恐れなきフロンティア

Chaseはごく少ないtokensしか使わないので、エージェント技能のない極小ローカルモデルがそれを**オフライン**で運べる——Chaseがエージェントである：ローカルツール優先、文脈を切り取ったマイクロタスク、厳格な契約、清掃、1回の修理——そして**フロンティア**モデルは恐れなく、まれに、最小文脈で使われる。**本当にテストした、文脈2048の360Mから3Bの6モデル**（モデルごとのRAM、ディスク、tokens、結果）：RAM 2 GB → Qwen2.5-0.5B、4 GB以上 → Qwen2.5-1.5B（Apache-2.0、自由な商用利用でテストした最大；3Bは研究専用ライセンスのため撤回）。レシピ、`tiny`/`frontier`プロファイル、正直な限界：[docs/modelos-pequenos-offline-frontera.md](docs/modelos-pequenos-offline-frontera.md)。

## Chaseエコシステム：どのリポジトリが何をするか

| 部品 | 何か | リンク |
|---|---|---|
| **Chase**（このリポジトリ） | エージェント：単一Goバイナリ、Markdownの脳、ローカルの手、モデルは必要なときだけ | [iglm/chase](https://github.com/iglm/chase) · [ショーケース](https://chase.lucasmateo.cloud) |
| **ChaseOS** | 起動の殻：今日はAlpine USB、明日はネイティブRustカーネル；エージェント論理を起動に入れない | [iglm/chase-os](https://github.com/iglm/chase-os) |
| **lectura-web-universal** | 唯一のGo依存：アカウントもcookiesもなく公開リンクを読む | [iglm/lectura-web-universal](https://github.com/iglm/lectura-web-universal) |
| **GemBridge**（任意） | Geminiとの大きな委託のための外部の手；それなしでChaseは完全 | [docs/gembridge.md](docs/gembridge.md) |
| **チュートリアル動画** | 練習付き学習順の30本の動画 | [docs/videos-tutoriales.md](docs/videos-tutoriales.md) |
| **判断あるブロックチェーン** | 署名ハッシュチェーン、did:keyアイデンティティ、無料Bitcoinアンカー、ERC-8004、x402；チェーン上にtokenも個人データもなし | [docs/blockchain.md](docs/blockchain.md) |

## 誰にも依存しないローカルモデル

ChaseはSHA-256で検証された自前エンジンで、あなたのRAMに合うローカルモデルを**自らダウンロードして使う**：Ollamaも何のプログラムも手でインストールせずに。ターミナル、desktop、Telegramで同じく、自然言語で：

| あなたのRAM | 推奨モデル | どうするか |
|---|---|---|
| 2 GB未満 | 安いAPIまたは決定論的0 tokensモード | `chase setup` |
| 2 GB | Qwen2.5 0.5B（Apache-2.0） | 「descárgalo」と言うか`chase modelo-local` |
| 4 GB以上 | Qwen2.5 1.5B（Apache-2.0） | 「descárgalo」と言うか`chase modelo-local` |

詳細、任意エンジン、限界：[docs/modelo-local-segun-hardware.md](docs/modelo-local-segun-hardware.md) · [docs/OFFLINE_AND_MODELS.md](docs/OFFLINE_AND_MODELS.md)。

## フロントエンド、コネクタ、MCP

`chase desktop`は配線されたボタン付きの完全な界面である：メインチャットと並行チャット、界面自体から含められるコネクタとMCPサーバ、グラフ、ノート、設定。ガイド：[docs/desktop-chats.md](docs/desktop-chats.md) · [docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md)。

## 状態と正直な限界

完全で検証可能な写真：[docs/ESTADO.md](docs/ESTADO.md) · アーキテクチャ：[docs/arquitectura.md](docs/arquitectura.md) · ツール：[docs/herramientas-locales.md](docs/herramientas-locales.md)。

自前のテーマフィルターも説教もない：どんなテーマもあなたが選ぶモデルへ流れる；自前の限界は運用的なものだけ（秘密、破壊的/重大なことへの確認、anti-SSRF、隠れたshellなし）で、プロバイダ/モデルが拒むものはその決定として宣言され、偽装されない：[docs/sin-filtros-propios.md](docs/sin-filtros-propios.md)。

宣言された保留、偽装なし：所有者の実電話での音声/OCRテスト、設計されたが構築されていないiPhone——Mac/Xcodeを要求する——、ローカル鍵で署名されたAPK——Play Storeではない；Chaseはどの店にも依存しない——、年間予測を確認する14日間の実節約測定。リポジトリ剪定監査：[docs/auditoria-poda-repo.md](docs/auditoria-poda-repo.md)。

## Chaseを支援

ChaseはMITライセンスで無料かつオープンソースであり、今後もそうあり続ける。役に立ち、その開発を支援したいなら、下のチャネルで任意に寄付できる。寄付は利用の条件ではなく、機能やサポートを買わず、ライセンスを変えない。

- **Binance Pay ID（Binance UID）：** `73300140`

<details>
<summary>暗号資産での寄付</summary>

- **USDT（BEP20 / BNB Smart Chainネットワーク）：** `0x21a82b85832c9bd69f09481ade36322aff25d125`
- **BTC（Bitcoinネットワーク）：** `16QGQmpUQBnkSLtwcQQk8oYvLP9Er6EJQT`
- **TRX（Tron / TRC20ネットワーク）：** `TT3zts896npdPcZgv8wTtJRQV7TJzSxaxv`

暗号資産を送る前に、この節でネットワークと完全なアドレスを常に検証すること：間違ったネットワークへ送ると資金を失う可能性がある。USDTには上記のBEP20ネットワークのみ、TRXにはTron（TRC20）ネットワークのみを使うこと；BinanceでのTRX最低入金：0,99 TRX超。

</details>

PayPalは確認された公開`paypal.me`リンクが存在するときに有効化される；プライバシーのため個人メールは公開されない。

---

<div align="center">

**Chaseは最も話すエージェントになりたいのではない。tokenあたり最も仕事をするエージェントになりたい。**

🐶 *小さく、忠実で、常に注意深く——使いすぎずに。*

</div>
