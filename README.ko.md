<div align="center">

[Español](README.md) · [English](README.en.md) · [中文](README.zh-CN.md) · [Português](README.pt.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [हिन्दी](README.hi.md)

# 🐶 Chase

### 손으로 일하고 필요할 때만 입을 쓰는 가벼운 개인 에이전트

**[⬇️ 설치](#-chase-설치--명령-하나)** ·
[Releases](https://github.com/iglm/chase/releases) ·
[제공자](docs/proveedores.md) ·
[저자의 기술](docs/tecnologias-del-autor.md) ·
[상태](docs/ESTADO.md) ·
[Filita](docs/filita.md) · [스마트 큐](docs/cola-inteligente.md) · [세균적 설계](docs/diseno-bacteriano.md) ·
[🎬 튜토리얼 영상](docs/videos-tutoriales.md)

**저자: Lucas Mateo Tabares Franco · MIT 라이선스 · Go · 단일 바이너리**

[![Release](https://img.shields.io/github/v/release/iglm/chase?label=release&color=84cc16)](https://github.com/iglm/chase/releases/latest)
[![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml)
[![Android](https://github.com/iglm/chase/actions/workflows/android.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/android.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![쇼케이스](https://img.shields.io/badge/vitrina-chase.lucasmateo.cloud-84cc16)](https://chase.lucasmateo.cloud)

![Chase, Lucas Mateo Tabares Franco의 진짜 시추](docs/assets/hero-chase.webp)

*Chase는 Lucas의 시추 이름을 가졌다: 작고, 충실하고, 항상 주의 깊다. 모든 것에 짖지 않는다. 먼저 보고, 계산하고, 기억을 찾는다… 그리고 필요할 때만 모델과 말한다.*

</div>

<div align="center">

## ⬇️ Chase 설치 — 명령 하나

**복사, 붙여넣기, Enter. 복잡한 URL 없이, 아무것도 컴파일하지 않고.** 그다음 안내 설정이 자동으로 열립니다. 이후에는 `chase`만.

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

### 🤖 Android — 직접 APK

**Android: 현재 APK 미공개(keystore 장벽). Termux나 WhatsApp/Telegram 사용**
· 모든 플랫폼과 버전:
[Releases](https://github.com/iglm/chase/releases)

### 📦 설치 프로그램 직접 다운로드 (명령 없이)

| 당신의 장비 | 다운로드 | 무엇을 하는가 |
|---|---|---|
| 🪟 Windows 10/11 | **[⬇️ chase-windows-amd64.zip](https://github.com/iglm/chase/releases/latest/download/chase-windows-amd64.zip)** | 압축을 풀고 `chase.exe setup` 실행; 그다음 `chase.exe` |
| 🤖 Android (전화) | APK 아직 공개되지 않음 — Termux | Termux나 Telegram/WhatsApp 사용 |
| 💾 휴대용 USB | **[⬇️ chase-usb-portable.zip](https://github.com/iglm/chase/releases/latest/download/chase-usb-portable.zip)** | USB에 압축을 풀고 Telegram/Desktop 런처 열기; 안내: [docs/usb-portable.md](docs/usb-portable.md) |
| 🐶 USB 미니 운영체제 | **[⬇️ chaseusb.apkovl.tar.gz](https://github.com/iglm/chase/releases/latest/download/chaseusb.apkovl.tar.gz)** | 최소 Alpine과 콘솔 속 Chase로 USB에서 x86_64 PC 부팅; 안내: [docs/usb-mini-sistema-operativo.md](docs/usb-mini-sistema-operativo.md) |
| 🐧 Linux PC/서버 | **[⬇️ chase-linux-amd64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-linux-amd64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/latest/download/chase-linux-amd64.deb)** | 압축 풀기(또는 `sudo apt install ./chase-linux-amd64.deb`)와 `chase setup` |
| 🍎 macOS Apple Silicon | **[⬇️ chase-macos-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-macos-arm64.tar.gz)** | 압축 풀고 `./chase setup` |
| 🍎 macOS Intel | **[⬇️ chase-macos-amd64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-macos-amd64.tar.gz)** | 압축 풀고 `./chase setup` |
| 📱 Termux (Android) | **[⬇️ chase-termux-android-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-termux-android-arm64.tar.gz)** | Termux에서 압축 풀고 `chase setup` |
| 🐧 Linux ARM64 / Raspberry Pi 64-bit | **[⬇️ chase-linux-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-linux-arm64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/latest/download/chase-linux-arm64.deb)** | 압축 풀거나 `.deb` 설치하고 `chase setup` |
| 🐧 Linux ARMv7 / ARMv6 / 386 | **[ARMv7](https://github.com/iglm/chase/releases/latest/download/chase-linux-armv7.tar.gz)** · **[ARMv6](https://github.com/iglm/chase/releases/latest/download/chase-linux-armv6.tar.gz)** · **[386](https://github.com/iglm/chase/releases/latest/download/chase-linux-386.tar.gz)** | 오래된 장비와 작은 보드 |
| 🖥️ Linux RISC-V / ppc64le / s390x | **[RISC-V](https://github.com/iglm/chase/releases/latest/download/chase-linux-riscv64.tar.gz)** · **[ppc64le](https://github.com/iglm/chase/releases/latest/download/chase-linux-ppc64le.tar.gz)** · **[s390x](https://github.com/iglm/chase/releases/latest/download/chase-linux-s390x.tar.gz)** | 서버와 특수 아키텍처 |
| 🔐 다운로드 검증 | **[SHA256SUMS.txt](https://github.com/iglm/chase/releases/latest/download/SHA256SUMS.txt)** | 파일의 SHA-256 비교 |
| 🗂️ 모든 버전 | **[Releases](https://github.com/iglm/chase/releases)** | 설치 프로그램 전체 이력 |

> 이미 Chase를 설치했다면: 아무것도 내려받지 말고 채팅 안에 **`/update`**라고 쓰면 스스로 최신 안정 버전으로 올라간다.

<div align="center">

끝나면, 어떤 시스템에서든:

**설치하면 안내 설정이 자동으로 열립니다**: 1단계 짧은 화면에는 OpenRouter, 당신의 RAM에 따른 MODELO LOCAL RECOMENDADO POR CHASE, 미리 구성된 7API, 안내형 Custom, "모두 보기" 뒤의 모든 제공자가 들어 있습니다 → **`chase`**는 채팅을, **`chase desktop`**은 데스크톱을 엽니다. Telegram과 WhatsApp은 선택 사항이며 절대 필수가 아닙니다. 설치 후에는 **`/update`**로 스스로 업데이트합니다.

플랫폼별 상세: [docs/instalacion.md](docs/instalacion.md)

🎬 **영상으로 보고 싶은가?** 학습 순서대로 각 영상 뒤 연습이 있는 30개 인터랙티브 튜토리얼 경로: [0부터 Chase — 튜토리얼 영상 재생목록](docs/videos-tutoriales.md)

</div>

---

## 🔓 자체 검열 없음: Chase는 합법적인 성인 콘텐츠를 제한하지 않습니다

**Chase는 성인 사이의 합법적인 성인 콘텐츠에 자체 필터나 검열을
추가하지 않습니다.** 이것은 소유자 Lucas Mateo Tabares Franco의
명시적이고 영구적인 결정입니다. Chase는 성인이 요청하는 합법적인
성인 주제를 제한하거나 설교하거나 거부하지 않습니다. 검색은 당신이
쓴 쿼리를 그대로 유지하고, 외부 모델이 거부하면 그 거부를 최종 답변으로
전달하는 대신 다른 경로를 시도합니다. 남는 경계는 법적·운영적 경계뿐입니다.
미성년자, 비동의 콘텐츠, 불법적인 모든 것은 항상 거부되며, 파괴적이거나
중대한 작업은 소유자의 확인을 요구합니다. 이 정책은 소유자의 명시적인
말 없이 뒤집어서는 안 됩니다: [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md).

현재 0.06 상태: 설치하면 안내 설정이 자동으로 열리고, 1단계는
OpenRouter, 당신의 RAM에 따라 Chase가 추천하는 로컬 모델, 미리 구성된
7API, 안내형 Custom, 그리고 "모두 보기" 뒤에 있는 전체 제공자 목록을 담은
짧은 화면입니다. "diagnostica mi celular"는 0 토큰으로 기기를 로컬에서
읽고 정직한 판정과 안전한 개선 계획을 줍니다. 대화의 실은 턴마다 수만
토큰을 태우지 않고 유지됩니다. APK는 keystore 차단 때문에 아직 공개되지
않았고, Android에서는 Termux나 Telegram/WhatsApp을 사용하며, Termux는
소유자의 실제 OPPO Reno 7a에 이미 성공적으로 설치되었습니다.

---

## 🧪 적대적 벤치마크: 1,000/1,000

2026-12-17 Chase는 컴파일된 바이너리에 대한 실제 적대적 배터리를 통과했습니다: **유료 모델(7API) 1,000/1,000, 로컬 모델 1,000/1,000**(Qwen2.5-1.5B + llama.cpp, Ollama 없음), 10개 카테고리 × 100개 케이스, **숨은 홀드아웃 양 엔진 100/100**, 무거운 작업 30/30(500,001행 CSV, 200페이지 문서, 10만 행 로그). Go가 계산·검색·집계하는 곳에서는 로컬이 유료와 동등하고, 1.5B의 한계는 긴 개방형 생성입니다. 정직한 상태: Linux + Telegram 배터리 테스트 완료, ChaseOS VM 검증 완료, 실제 하드웨어 대기 중. 다운로드: [최신 릴리스](https://github.com/iglm/chase/releases/latest)(0.06 배포됨. 새 시리즈 0.01–0.06, 최신 릴리스만).




## 🚀 0.01–0.06 새 기능 (새 시리즈, 0.06 배포됨)

Lucas Mateo Tabares Franco의 명령(2026-12-18)으로 이전 릴리스는 삭제되고 번호가 다시 시작되었습니다: **0.01 → 0.02 → 0.03 → 0.04 → 0.05 → 0.06**, 최신 릴리스만 공개됩니다. 버전별 노트는 [CHANGELOG.md](CHANGELOG.md)와 [docs/version-0.06.md](docs/version-0.06.md)에 있습니다.

- **0.02 · PyBot 규칙, 그림자 심판**: 0토큰 결정론적 심판이 매 턴을 관찰하고 기록하며 진실한 푸터를 남기지만, 대화를 납치하거나 막지 않습니다. 안전과 안티 인젝션이 항상 이기고, 지식은 출처·유효기간·해시가 있는 데이터로 이동하며 만료되거나 출처가 없으면 닫혀 실패하고, 큐레이터가 과잉을 가지칩니다([PyBot 규칙](docs/reglas-pybot.md)).
- **0.03 · 유창한 대화 응축, 모델 우선**: 모델이 대화하고 도구가 손이며 규칙은 문지기가 되지 않고 가속합니다. 4층 메모리(기록, 상태, 구조화된 요약, 장기), 12개의 넓은 손, 출처가 있는 타입 상태 를 상속하는 후속 질문, 검증되고 멱등하며 타임아웃이 있는 도구 호출, 그리고 결코 침묵하지 않습니다: 실패는 선언됩니다([유창한 대화](docs/conversacion-fluida.md)).
- **0.04 · 데스크톱 제어 센터**: `chase desktop`은 Hermes에서 영감을 받았으나 코드를 복사하지 않은 제어 센터로, 작은 대기열·도구·메모리·파일·예산을 위한 **연결된 버튼 102개**, 복제·지우기·내보내기가 가능한 세션, 시스템 테마, 단축키와 접근성, 안티 심링크·안티 비밀 파일 격리를 갖춥니다([데스크톱](docs/desktop-chats.md)).
- **0.05 · 설치 프로그램 수리와 쉬운 1단계**: Termux는 실제 Android 바이너리(PIE, “e_type 2” 해결)를 받고 설치 프로그램이 안내 설정을 자동으로 엽니다. 1단계는 Hermes 스타일의 짧은 화면으로 실제 메모리에 따른 MODELO LOCAL RECOMENDADO POR CHASE와 로컬 보조 모델, 미리 설정된 7API(키만 붙여넣기), 안내형 Custom을 보여줍니다.
- **0.06 · 진짜 휴대폰 진단**: Chase가 실행 중인 기기(모델, Android, RAM, 저장공간, 읽을 수 있으면 배터리, 큰 폴더)를 0토큰, 모델 없이 읽고, 아직 쓸 만한지, 무엇이 느리게 하는지, 안전한 개선 계획을 알려줍니다. 확인 없이는 아무것도 지우지 않습니다. 또한 대화의 실이 유지되고 합법적인 성인 콘텐츠는 검열되지 않습니다.
- **결코 막지 않는 병렬 서브에이전트 작은 대기열**: 작업 중 다른 것을 요청하면 줄에서의 위치와 함께 즉시 접수 확인하고, 빠른 결정론적 작업은 미션을 멈추지 않고 0토큰으로 해결되며, 서로 다른 채팅은 병렬로 실행되고, 미션 안에서는 무리가 독립 부분을 병렬화합니다([작은 대기열](docs/filita.md) · [무리](docs/swarm-subagentes.md)).
- **Termux와 모든 플랫폼 전문가**: 먼저 읽기 전용 감사(`chase plataforma`, 별칭 `chase termux`), 되돌릴 수 있고 확인된 변경, root도 proot도 불필요, PC·서버·USB·전화를 위한 플랫폼별 가이드([Termux 전문가](docs/termux-experto.md) · [모든 플랫폼](docs/plataformas-experto.md)).
- **웹 검색 먼저**: 시사 질문에는 Chase가 답하기 전에 웹을 검색하고, 첫 엔진이 실패하면 두 번째 엔진과 질의 재구성을 사용하며, 사용한 출처를 인용하고, 문이 조작된 인용을 막습니다. 살아 있는 출처가 없으면 채우지 않고 그렇게 선언합니다.
- **라이브 카탈로그 폴백**: 폴백 체인은 API 라이브 카탈로그에서 실제로 사용 가능한 모델로 구축되며 프로브로 검증됩니다(강함 → 저렴 → 로컬 → 규칙). API에서는 보이는 모델이 `chase` 하나뿐이며 내부에서 확장됩니다.
- **Wasm 플라스미드**: 매니페스트, SHA-256, 허용된 기능을 갖춘 WebAssembly 상자(wazero, 순수 Go) 속 작은 휴대용 스킬. 네트워크 없음, 파일 없음, 비밀 없음, 메모리와 시간 상한, 0토큰([Wasm 플라스미드](docs/plasmidos-wasm.md)).
- **브레이크가 있는 Hermes식 자기 개선**: Chase는 자체 개선을 제안하고 준비할 수 있지만, 결과가 따르는 것은 소유자 확인 없이 적용되지 않고, 생산자는 결코 스스로 승인하지 않으며, 각 개선은 봉인 전에 증거로 테스트됩니다.

**시리즈의 정직한 상태**: APK는 공개되지 않았고(keystore 차단; Android에서는 Termux나 Telegram/WhatsApp 사용), ISO/ChaseOS는 가상 머신에서 검증되었으며 **실제 하드웨어에서는 테스트되지 않았고**, Termux 패키지는 소유자의 실제 OPPO Reno 7a에 이미 성공적으로 설치되었지만 모든 브랜드의 모든 모델에서 테스트된 것은 아닙니다. 당신의 전화 감사가 가이드의 가정보다 우선합니다. 전체 그림은 [docs/ESTADO.md](docs/ESTADO.md)。
---

## 한 문장의 생각

> **손이 일을 하고, 입은 설명만 한다.**

무거운 에이전트는 전체 이력을 매 턴에 넣고, 항상 모든 skills를 불러오며, 시간을 말하기 위해서까지 모델을 부른다. Chase는 반대이다. 잘 정돈된 농장처럼: 저울이 달고, 계산기가 계산하고, 공책이 기억하고, 관리인은 손이 이미 한 일을 설명만 한다.

| 농장에서 | Chase에서 | 비용 |
|---|---|---:|
| 저울은 커피 무게에 의견을 내지 않는다 | 정확한 Go 도구: 계산, 데이터, 문서, 계획 | **0 tokens** |
| 공책은 중요한 것만 보관한다 | Markdown 뇌 기억, 관련 조각 | **0 tokens** |
| 아는 길은 묻지 않는다 | 결정적 라우터: 시간, 상태, 예산, 기억 | **0 tokens** |
| 주인은 결정할 때만 부른다 | 일상 싼 모델, 강한 모델은 드물고 명시적 | 단단한 예산 |
| 창고 문에는 자물쇠가 있다 | Allowlist, anti-SSRF, shell 없음, 상태 0600 | 안전 먼저 |

**Chase는 서버에도 GemBridge에도 Gemini에도 의존하지 않는다.** 완전히 홀로 일하고, 잦은 일은 오프라인으로, 당신의 PC, 서버, 전화에서 돈다. GemBridge는 큰 위탁을 위한 **선택적** 외부 손이다; 없으면 Chase는 똑같이 계속되고 위탁은 기다린다.

> Chase와 말하는 데 Telegram도 WhatsApp도 필요 없다: `chase`가 터미널 채팅을 열고 `chase desktop`가 로컬 데스크톱을 연다.

현행 버전은 항상 위 배지와 [Releases](https://github.com/iglm/chase/releases/latest)의 것이다 —이 README는 내일 낡을 숫자를 얼리지 않는다—; 이력과 버전별 노트는 [CHANGELOG.md](CHANGELOG.md)에 있다. 설치 프로그램과 APK는 안정 버전마다 [Releases](https://github.com/iglm/chase/releases)에 공개된다; 이미 설치된 Chase는 `/update`로 업데이트한다 —SHA-256 체크섬 검증, 이전 버전 백업, 체크섬이 없으면 설치하지 않음— 어떤 고객도 모르는 새 낡지 않도록.

## 증거, 연기가 아니다

![Tokens: Chase 대 Hermes](docs/assets/tokens-chase-vs-hermes.svg)

- 같은 일을 측정: **Chase 772 tokens 대 Hermes 15.565** ([docs/chase-vs-hermes.md](docs/chase-vs-hermes.md)).
- **오프라인 시험 1.000개에서 1.000/1.000** 배터리 ([docs/pruebas-1000.md](docs/pruebas-1000.md)).
- 실패가 기록되고 숨겨지지 않은 전문 벤치마크 ([docs/benchmark-profesional.md](docs/benchmark-profesional.md)).
- 약점과 함께 정직한 에이전트별 비교 ([docs/comparativa-agentes.md](docs/comparativa-agentes.md)).
- 맞는 답마다 비용으로 재고 실패와 함께 기록한 모델 맞대결.

## 내부에서 어떻게 일하는가

![Chase 아키텍처](docs/assets/arquitectura-chase.svg)

1. **결정적 라우터** — 모델 없는 시간, 날짜, 상태, 예산, 기억 검색.
2. **로컬 도구 먼저** — Go에서 정확한 계산, 변환, 데이터, 문서, 계획.
3. **뇌 기억** — `MEMORY.md` 인덱스 <10 KB + 주제 + 일기; 로컬 BM25/의미 검색과 관련 조각만.
4. **예산 있는 포장자** — 짧은 시스템 + 실 + 들어가는 조각 + 질문; 턴마다와 날마다 상한, JSONL 장부, 닫힌 실패.
5. **실행 전 계획** — 5개 필드 계획, 상태와 증거 있는 단계, 로컬 단계 일괄 실행과 done-check.
6. **단계별 모델** — 일상은 싸게, 강한 모델은 드물게만; 탐침으로 검증된 자동 백업 사슬.
7. **요청 시 skills** — 한 줄 인덱스; 본문은 주제가 맞을 때만 불러온다.

## 능력과 안내 지도

| 능력 | 상태 | 안내 |
|---|---|---|
| Go stdlib 아키텍처, 로컬 0 tokens, 최소 모델 | 사용 가능 | [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) |
| 크레딧과 함께 저자 다른 저장소의 기술 | 사용 가능 | [docs/tecnologias-del-autor.md](docs/tecnologias-del-autor.md) |
| 자체 저장소의 Go 통합 (1차 물결) | 사용 가능 | [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) |
| 보편 기술: 파일, 연표, 증거 (0 tokens) | 사용 가능 | [docs/habilidades-universales.md](docs/habilidades-universales.md) |
| 단계 A/B: 장갑 + 로컬 도구 (중복, 표, 원장, GPS 사진, 암호화 백업, doctor) | `/update` 통한 다음 안정판 | [docs/fase-a-b-blindaje-herramientas.md](docs/fase-a-b-blindaje-herramientas.md) |
| 현장 일: 농장/Excel 기록, 방문 일정, 일당 (0 tokens) | 사용 가능 | [docs/trabajo-de-campo.md](docs/trabajo-de-campo.md) |
| 로컬 상호연결 그래프 (desktop/Android) | 사용 가능 | [docs/GRAPH_ENGINEERING.md](docs/GRAPH_ENGINEERING.md) |
| 작은 모델로 오프라인 + 두려움 없는 프론티어 | 사용 가능 | [docs/OFFLINE_AND_MODELS.md](docs/OFFLINE_AND_MODELS.md) |
| 클래스별 보조 모델: 정의, API 없는 로컬, 실시간 가격 | 사용 가능 | [docs/modelos-auxiliares.md](docs/modelos-auxiliares.md) · [docs/auxiliares-locales.md](docs/auxiliares-locales.md) |
| 안전한 Binance Spot, 기본 읽기 전용 | 사용 가능 | [docs/TRADING.md](docs/TRADING.md) |
| 보편 트레이딩과 기술 분석 엔진 (선택 모듈) | 사용 가능, 기본 paper/읽기 전용 | [docs/TRADING.md](docs/TRADING.md) |
| Chase Negocios: CPM/PERT, 획득 가치, KPIs, Pareto/RFM, 손익분기 (로컬이고 자유) | 사용 가능, 0 tokens | [docs/negocios.md](docs/negocios.md) |
| Paper 분석 트레이딩: 롤링 상관, 달력 띠, AR(p) 기준선, 비용 있는 기록 | 사용 가능, 분석/paper만 | [docs/TRADING.md](docs/TRADING.md) |
| 커넥터, MCP, CLI | 사용 가능 | [docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md) |
| Binance/암호 기부 | 활성 | [Chase 후원](#chase-후원) · [.github/FUNDING.yml](.github/FUNDING.yml) |
| 전화 진단, 살아 있는 대화의 실, 자체 검열 없는 합법적인 성인 콘텐츠 (0.06) | 사용 가능 | [docs/version-0.06.md](docs/version-0.06.md) · [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md) |
| 버전 이력 | 최신 | [CHANGELOG.md](CHANGELOG.md) |

## 배낭에 무엇을 가졌는가

![결정적 도구 120개](docs/assets/herramientas-120.svg)

- **배울 명령 없는 자연 언어**: 찾기, 링크 읽기, 기억하기, 일정, 프로젝트 만들기, Gemini 위탁은 보통 문장으로 부탁한다. `/update`, `/goal`, `/status`는 있지만 의무가 아니다.
- **Go에 미리 실린 도구**: 계산기와 변환 —arroba, 커피 carga, fanegada 포함—, 금융·통계·농업 다단계 사슬, **결정적 도구 120개** 마스터 카탈로그, 보편 스위트와 고급 Excel/PDF/저장소 스위트. 모두 로컬, shell 없음.
- **데이터, 형식, 무거운 책**: 콜롬비아 숫자 CSV/TSV/JSON, 오피스 소프트웨어, SHA-256 기록 있는 변환, 페이지별 인용 있는 PDF —ToUnicode 지도, 읽을 수 없는 글은 결코 인용하지 않음—, EPUB, 로컬 의미 기억과 문서별 인용 있는 NotebookLM식 완전 폴더.
- **인용 있는 인터넷**: [lectura-web-universal](https://github.com/iglm/lectura-web-universal)로 계정도 cookies도 없이 공개 링크 읽기, 기본 키 없는 검색, 출처 [1][2] 있는 종합, 지어낸 인용을 막는 관문. 날씨, RSS 헤드라인, 공식 TRM은 항상 출처와 시간과 함께.
- **매일 사용**: snooze 있는 알림, 노트, 목록과 할 일, `.ics` 내보내기 있는 로컬 일정표, 문서, 프로젝트 모드, **결코 홀로 보내지 않는** 로컬 메일, shell 없는 안전 자동화, 선언된 음성 노트.
- **다양한 커넥터, MCP, CLI**: desktop, Android, Termux, Linux에서 단일 등록부; «커넥터»라고 말하면 Chase가 0 tokens로 그 장비에서 활성인 것을 나열한다 ([docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md)).
- **안전한 Binance Spot**: 네이티브 Go stdlib 클라이언트, 기본 testnet과 읽기 전용, 출금은 코드에서 막힘; «saldo binance», «precio binance BTCUSDT», 시험 주문은 0 tokens ([docs/BINANCE.md](docs/BINANCE.md)).
- **채널**: CLI, 네이티브 Android APK —채팅, Keystore 암호화 설정, 전화 속 스페인어 음성과 OCR—, 소유자 승인 페어링 있는 Telegram, 닫혀 실패하는 allowlist WhatsApp, shell 없는 안전 cron.
- **`/goal`, 계획자, 프롬프트 개선자**: 계획된 지속 목표, 의존성과 의무 증거 있는 계획 엔진, 0 tokens 부탁 자동번역. 좋은 계획은 시간을 아낀다.
- **GemBridge 통한 Gemini 선택 위임**: 계약 `chase-gembridge-v1`, 원자 lease와 heartbeat 있는 위탁, 증거와 해시 있는 납품, Chase에서 기계 검증. 생산자 ≠ 검증자. [docs/contrato-chase-gembridge.md](docs/contrato-chase-gembridge.md)

![선택적 GemBridge](docs/assets/gembridge-opcional.svg)

## 문을 골라라: 1단계 짧은 선택기

![여러 문 가운데 제공자를 고르는 Chase](docs/assets/proveedores-chase.webp)

Chase는 **OpenAI 호환 Chat Completions**를 말하므로 단일 API와 결혼하지 않았다. `chase setup`과 Android **Configurar**에서 목록에서 고르면 Chase가 기본 URL, 키 변수, 초기 모델을 채운다 —모두 편집 가능—:

**OpenRouter** (권장) · Google Gemini · OpenAI · Groq · Together AI · DeepSeek · Mistral AI · xAI · **OmniRouter.app** · 로컬 **9Router** · 로컬 **OmniRoute** · LiteLLM Proxy · Ollama Cloud · 로컬 Ollama · LM Studio · FreeLLM/freelm · llama.cpp · LocalAI · vLLM · Jan · GPT4All · 다른 OpenAI 호환.

Chase는 **OpenRouter**, 각 플랫폼의 **공식 API**, 또는 당신의 장비 속 **로컬 모델**을 제안한다; 회색 플랫폼은 권장하지 않는다. 이미 있는 호환 설정은 권장으로는 나타나지 않고 계속 작동한다.

```bash
CHASE_PROVIDER=openrouter
OPENROUTER_API_KEY=tu-clave

# o un gateway local corriendo en tu equipo:
CHASE_PROVIDER=9router
NINE_ROUTER_API_KEY=tu-clave
```

제공자의 키가 다른 host로 조용히 보내지는 일은 결코 없고, 문을 바꿔도 지갑은 열리지 않는다: 단단한 예산과 장부가 똑같이 지배한다. 완전한 표, 설명된 동명이의, 규칙: [docs/proveedores.md](docs/proveedores.md).

키가 없으면 Chase는 결정적 + 기억으로 0 tokens에 일한다. 키는 환경이나 Android Keystore로만 가고, 저장소 파일에도 채팅에도 결코 들어가지 않는다; 장부는 질문 글을 결코 저장하지 않는다.

## 설치와 첫 시험

> ⬆️ 한 단계 설치 명령은 **맨 위, [Chase 설치](#-chase-설치--명령-하나)**에 있다. 이 절은 상세와 코드에서 컴파일이다.

![Chase 플랫폼](docs/assets/plataformas-chase.svg)

Linux, macOS, Windows, Termux, Android APK: [docs/instalacion.md](docs/instalacion.md) · [docs/android.md](docs/android.md) · [docs/plataformas.md](docs/plataformas.md) —각 플랫폼에서 기대할 것, 정직한 Android 한계를 데스크톱에 강요하지 않고—.

```bash
go build -o chase ./cmd/chase
./chase setup                  # configuración guiada, selector corto del Paso 1
./chase "¿qué hora es?"         # determinista, 0 tokens
./chase "convierte 2 cargas a kilos"
./chase "planifica: vender mi libro sin gastar tokens"
./chase -dry "¿cómo ahorro tokens?"   # muestra prompt y estimación
```

그리고 Telegram에서는, 명령을 배우지 않고:

```text
lee la carpeta /ruta/de/mis/libros
busca fertilización en café en mi carpeta
recuérdame mañana a las 7 buscar el precio del café
/goal vender mi libro sin gastar tokens
/update
```

## 저장소 구조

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

Go 1.23, 표준 라이브러리; 유일한 의존: `github.com/iglm/lectura-web-universal`, 자체 웹 읽기 엔진. 임의 shell 없음, 세션 cookies 없음, 내려받을 플러그인 없음, anti-SSRF, 닫혀 실패하는 allowlist, 0600 권한 원자 상태. 완전한 강화: [docs/endurecimiento.md](docs/endurecimiento.md) · [docs/blindaje-integral-chase-go.md](docs/blindaje-integral-chase-go.md).

## 저자 다른 저장소의 기술

Chase는 **Lucas Mateo Tabares Franco**가 다른 자체 저장소에서 만든 기술을 모아 Go와 단일 바이너리에 맞췄다: 유일한 의존으로서 [lectura-web-universal](https://github.com/iglm/lectura-web-universal), 의미 기억 속 자체 [turbovec-companion](https://github.com/iglm/turbovec-companion), 계정 없는 X/Facebook 컴패니언, [gembridge-companion-go](https://github.com/iglm/gembridge-companion-go) 통한 선택 위임, 공개 연속성과 연구 방법. 사적 뇌는 들어가지 않는다; 공개에서는 방법만. 크레딧, 라이선스, 무엇이 통합됐고 무엇이 선택이며 저자가 컴패니언을 개선할 때 Chase가 어떻게 업데이트되는지 정식 지도: [docs/tecnologias-del-autor.md](docs/tecnologias-del-autor.md). 1차 물결 통합 지도 (어떤 Go 저장소가 이미 Chase에 살고, 무엇이 재구현이고, 무엇이 선택이며, 무엇이 아직 주장되지 않는가): [docs/integracion-repos-go.md](docs/integracion-repos-go.md). 뇌 상호연결 그래프, 로컬이고 0 tokens (desktop, Android, `chase graph`): [docs/grafo-interconexiones.md](docs/grafo-interconexiones.md).

## 극소 오프라인 모델과 두려움 없는 프론티어

Chase는 아주 적은 tokens를 쓰므로 에이전트 기술 없는 극소 로컬 모델이 그것을 **오프라인**으로 나를 수 있다 —Chase가 에이전트이다: 로컬 도구 먼저, 맥락을 자른 마이크로 작업, 엄격한 계약, 청소, 한 번 수리— 그리고 **프론티어** 모델은 두려움 없이, 드물게, 최소 맥락으로 쓰인다. **정말 시험한 문맥 2048의 360M부터 3B까지 모델 6개** (모델마다 RAM, 디스크, tokens, 결과): RAM 2 GB → Qwen2.5-0.5B, 4 GB 이상 → Qwen2.5-1.5B (Apache-2.0, 자유 상업 사용으로 시험한 가장 큰 것; 3B는 연구 전용 라이선스 때문에 철회). 조리법, `tiny`/`frontier` 프로필, 정직한 한계: [docs/modelos-pequenos-offline-frontera.md](docs/modelos-pequenos-offline-frontera.md).

## Chase 생태계: 어떤 저장소가 무엇을 하는가

| 조각 | 무엇인가 | 링크 |
|---|---|---|
| **Chase** (이 저장소) | 에이전트: 단일 Go 바이너리, Markdown 뇌, 로컬 손, 모델은 필요할 때만 | [iglm/chase](https://github.com/iglm/chase) · [쇼케이스](https://chase.lucasmateo.cloud) |
| **ChaseOS** | 부팅 껍질: 오늘 Alpine USB, 내일 네이티브 Rust 커널; 에이전트 논리를 부팅에 넣지 않음 | [iglm/chase-os](https://github.com/iglm/chase-os) |
| **lectura-web-universal** | 유일한 Go 의존: 계정도 cookies도 없이 공개 링크 읽기 | [iglm/lectura-web-universal](https://github.com/iglm/lectura-web-universal) |
| **GemBridge** (선택) | Gemini와 큰 위탁을 위한 외부 손; 그것 없이 Chase 완전 | [docs/gembridge.md](docs/gembridge.md) |
| **튜토리얼 영상** | 연습 있는 학습 순서 영상 30개 | [docs/videos-tutoriales.md](docs/videos-tutoriales.md) |
| **판단 있는 블록체인** | 서명 해시 사슬, did:key 정체성, 무료 Bitcoin 닻, ERC-8004, x402; 사슬에 token도 개인 데이터도 없음 | [docs/blockchain.md](docs/blockchain.md) |

## 누구에게도 의존하지 않는 로컬 모델

Chase는 SHA-256으로 검증된 자체 엔진으로 당신의 RAM에 맞는 로컬 모델을 **스스로 내려받아 쓴다**: Ollama도 어떤 프로그램도 손으로 설치하지 않고. 터미널, desktop, Telegram에서 똑같이, 자연 언어로:

| 당신의 RAM | 권장 모델 | 어떻게 |
|---|---|---|
| 2 GB 미만 | 싼 API 또는 결정적 0 tokens 모드 | `chase setup` |
| 2 GB | Qwen2.5 0.5B (Apache-2.0) | «descárgalo»라고 말하거나 `chase modelo-local` |
| 4 GB 이상 | Qwen2.5 1.5B (Apache-2.0) | «descárgalo»라고 말하거나 `chase modelo-local` |

상세, 선택 엔진, 한계: [docs/modelo-local-segun-hardware.md](docs/modelo-local-segun-hardware.md) · [docs/OFFLINE_AND_MODELS.md](docs/OFFLINE_AND_MODELS.md).

## 프론트엔드, 커넥터, MCP

`chase desktop`은 배선된 버튼 있는 완전한 인터페이스이다: 주 채팅과 병행 채팅, 인터페이스 자체에서 포함할 수 있는 커넥터와 MCP 서버, 그래프, 노트, 설정. 안내: [docs/desktop-chats.md](docs/desktop-chats.md) · [docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md).

## 상태와 정직한 한계

완전하고 검증 가능한 사진: [docs/ESTADO.md](docs/ESTADO.md) · 아키텍처: [docs/arquitectura.md](docs/arquitectura.md) · 도구: [docs/herramientas-locales.md](docs/herramientas-locales.md).

자체 주제 필터도 설교도 없다: 어떤 주제든 당신이 고른 모델로 흐른다; 자체 한계는 운영적인 것뿐 (비밀, 파괴적/중대한 것에 대한 확인, anti-SSRF, 숨은 shell 없음)이고 제공자/모델이 거부하는 것은 그 결정으로 선언되며 위장되지 않는다: [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md).

선언된 보류, 위장 없음: 실제 전송을 위한 자체 WhatsApp 번호, 소유자 실제 전화에서 음성/OCR 시험, 설계됐지만 구축되지 않은 iPhone —Mac/Xcode를 요구함—, 로컬 키로 서명된 APK —Play Store가 아님; Chase는 어떤 가게에도 의존하지 않음—, 연간 전망을 확인할 14일 실제 절약 측정. 저장소 가지치기 감사: [docs/auditoria-poda-repo.md](docs/auditoria-poda-repo.md).

## Chase 후원

Chase는 MIT 라이선스로 무료이고 오픈 소스이며 앞으로도 그럴 것이다. 쓸모 있고 그 개발을 후원하고 싶다면 아래 채널로 자발적으로 기부할 수 있다. 기부는 사용 조건이 아니고, 기능이나 지원을 사지 않으며, 라이선스를 바꾸지 않는다.

- **Binance Pay ID (Binance UID):** `73300140`

<details>
<summary>암호화폐 기부</summary>

- **USDT (BEP20 / BNB Smart Chain 네트워크):** `0x21a82b85832c9bd69f09481ade36322aff25d125`
- **BTC (Bitcoin 네트워크):** `16QGQmpUQBnkSLtwcQQk8oYvLP9Er6EJQT`
- **TRX (Tron / TRC20 네트워크):** `TT3zts896npdPcZgv8wTtJRQV7TJzSxaxv`

암호화폐를 보내기 전에 이 절에서 네트워크와 완전한 주소를 항상 검증하라: 잘못된 네트워크로 보내면 자금을 잃을 수 있다. USDT에는 위에 표시된 BEP20 네트워크만, TRX에는 Tron(TRC20) 네트워크만 쓰라; Binance에서 TRX 최소 입금: 0,99 TRX 초과.

</details>

PayPal은 확인된 공개 `paypal.me` 링크가 존재할 때 활성화될 것이다; 프라이버시를 위해 개인 메일은 공개되지 않는다.

---

<div align="center">

**Chase는 가장 많이 말하는 에이전트가 되고 싶지 않다. token마다 가장 많은 일을 하는 에이전트가 되고 싶다.**

🐶 *작고, 충실하고, 항상 주의 깊게 — 너무 많이 쓰지 않고.*

</div>
