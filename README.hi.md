<div align="center">

[Español](README.md) · [English](README.en.md) · [中文](README.zh-CN.md) · [Português](README.pt.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [हिन्दी](README.hi.md)

# 🐶 Chase

### हाथों से काम करने वाला और ज़रूरत पर ही मुँह खर्च करने वाला हल्का व्यक्तिगत एजेंट

**[⬇️ स्थापित करें](#-chase-स्थापित-करें--एक-ही-आदेश)** ·
[Releases](https://github.com/iglm/chase/releases) ·
[प्रदाता](docs/proveedores.md) ·
[लेखक की तकनीकें](docs/tecnologias-del-autor.md) ·
[स्थिति](docs/ESTADO.md) ·
[Filita](docs/filita.md) · [स्मार्ट कतार](docs/cola-inteligente.md) · [जीवाणु डिज़ाइन](docs/diseno-bacteriano.md) ·
[🎬 ट्यूटोरियल वीडियो](docs/videos-tutoriales.md)

**लेखक: Lucas Mateo Tabares Franco · MIT लाइसेंस · Go · एक ही बाइनरी**

[![Release](https://img.shields.io/github/v/release/iglm/chase?label=release&color=84cc16)](https://github.com/iglm/chase/releases/latest)
[![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml)
[![Android](https://github.com/iglm/chase/actions/workflows/android.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/android.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![शोकेस](https://img.shields.io/badge/vitrina-chase.lucasmateo.cloud-84cc16)](https://chase.lucasmateo.cloud)

![Chase, Lucas Mateo Tabares Franco का असली शिह त्ज़ू](docs/assets/hero-chase.webp)

*Chase Lucas के शिह त्ज़ु का नाम धारण करता है: छोटा, वफ़ादार और हमेशा सतर्क। वह हर बात पर नहीं भौंकता। पहले देखता है, गणना करता है, अपनी स्मृति में खोजता है… और केवल ज़रूरत हो तो मॉडल से बात करता है।*

</div>

<div align="center">

## ⬇️ Chase स्थापित करें — एक ही आदेश

**कॉपी, चिपकाएँ, Enter। जटिल URL बिना, कुछ भी संकलित किए बिना।** उसके बाद निर्देशित सेटअप अपने आप खुलता है; फिर केवल `chase`।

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

### 🤖 Android — सीधा APK

**Android: वर्तमान APK प्रकाशित नहीं (keystore रुकावट); Termux या WhatsApp/Telegram उपयोग करो**
· सभी प्लेटफ़ॉर्म और संस्करण:
[Releases](https://github.com/iglm/chase/releases)

### 📦 इंस्टॉलर सीधे डाउनलोड करें (आदेश बिना)

| आपका उपकरण | डाउनलोड | आप क्या करते हैं |
|---|---|---|
| 🪟 Windows 10/11 | **[⬇️ chase-windows-amd64.zip](https://github.com/iglm/chase/releases/latest/download/chase-windows-amd64.zip)** | अनज़िप करें और `chase.exe setup` चलाएँ; फिर `chase.exe` |
| 🤖 Android (फ़ोन) | APK अभी प्रकाशित नहीं — Termux | Termux या Telegram/WhatsApp उपयोग करो |
| 💾 पोर्टेबल USB | **[⬇️ chase-usb-portable.zip](https://github.com/iglm/chase/releases/latest/download/chase-usb-portable.zip)** | USB में अनज़िप करें, Telegram/Desktop लॉन्चर खोलें; मार्गदर्शिका: [docs/usb-portable.md](docs/usb-portable.md) |
| 🐶 USB मिनी ऑपरेटिंग सिस्टम | **[⬇️ chaseusb.apkovl.tar.gz](https://github.com/iglm/chase/releases/latest/download/chaseusb.apkovl.tar.gz)** | न्यूनतम Alpine और कंसोल में Chase के साथ USB से x86_64 PC बूट करता है; मार्गदर्शिका: [docs/usb-mini-sistema-operativo.md](docs/usb-mini-sistema-operativo.md) |
| 🐧 Linux PC/सर्वर | **[⬇️ chase-linux-amd64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-linux-amd64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/latest/download/chase-linux-amd64.deb)** | अनज़िप करें (या `sudo apt install ./chase-linux-amd64.deb`) और `chase setup` |
| 🍎 macOS Apple Silicon | **[⬇️ chase-macos-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-macos-arm64.tar.gz)** | अनज़िप करें और `./chase setup` |
| 🍎 macOS Intel | **[⬇️ chase-macos-amd64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-macos-amd64.tar.gz)** | अनज़िप करें और `./chase setup` |
| 📱 Termux (Android) | **[⬇️ chase-termux-android-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-termux-android-arm64.tar.gz)** | Termux में अनज़िप करें और `chase setup` |
| 🐧 Linux ARM64 / Raspberry Pi 64-bit | **[⬇️ chase-linux-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-linux-arm64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/latest/download/chase-linux-arm64.deb)** | अनज़िप करें या `.deb` स्थापित करें और `chase setup` |
| 🐧 Linux ARMv7 / ARMv6 / 386 | **[ARMv7](https://github.com/iglm/chase/releases/latest/download/chase-linux-armv7.tar.gz)** · **[ARMv6](https://github.com/iglm/chase/releases/latest/download/chase-linux-armv6.tar.gz)** · **[386](https://github.com/iglm/chase/releases/latest/download/chase-linux-386.tar.gz)** | पुराने उपकरण और छोटे बोर्ड |
| 🖥️ Linux RISC-V / ppc64le / s390x | **[RISC-V](https://github.com/iglm/chase/releases/latest/download/chase-linux-riscv64.tar.gz)** · **[ppc64le](https://github.com/iglm/chase/releases/latest/download/chase-linux-ppc64le.tar.gz)** · **[s390x](https://github.com/iglm/chase/releases/latest/download/chase-linux-s390x.tar.gz)** | सर्वर और विशेष वास्तुकलाएँ |
| 🔐 डाउनलोड सत्यापित करें | **[SHA256SUMS.txt](https://github.com/iglm/chase/releases/latest/download/SHA256SUMS.txt)** | अपनी फ़ाइल का SHA-256 तुलना करें |
| 🗂️ सभी संस्करण | **[Releases](https://github.com/iglm/chase/releases)** | इंस्टॉलर का पूर्ण इतिहास |

> आपने Chase पहले से स्थापित किया है: कुछ डाउनलोड न करें, चैट के अंदर **`/update`** लिखें और वह स्वयं नवीनतम स्थिर संस्करण पर चढ़ जाता है।

<div align="center">

समाप्ति पर, किसी भी प्रणाली में:

**इंस्टॉल करने पर निर्देशित सेटअप अपने आप खुलता है**: चरण 1 की छोटी स्क्रीन में OpenRouter, तुम्हारी RAM के अनुसार MODELO LOCAL RECOMENDADO POR CHASE, पहले से कॉन्फ़िगर किया 7API, निर्देशित Custom और «सभी देखें» के पीछे सभी प्रदाता हैं → **`chase`** चैट खोलता है · **`chase desktop`** डेस्कटॉप। Telegram और WhatsApp वैकल्पिक हैं, कभी शर्त नहीं। इंस्टॉल होने के बाद वह **`/update`** से खुद अपडेट होता है।

प्लेटफ़ॉर्म अनुसार विवरण: [docs/instalacion.md](docs/instalacion.md)

🎬 **वीडियो में देखना पसंद है?** सीखने के क्रम में और हर एक के बाद अभ्यास के साथ 30 वीडियो का इंटरैक्टिव ट्यूटोरियल मार्ग: [शून्य से Chase — ट्यूटोरियल वीडियो प्लेलिस्ट](docs/videos-tutoriales.md)

</div>

---

## 🔓 अपनी कोई सेंसरशिप नहीं: Chase कानूनी वयस्क सामग्री को सीमित नहीं करता

**Chase वयस्कों के बीच कानूनी वयस्क सामग्री पर अपने कोई फ़िल्टर या
सेंसरशिप नहीं जोड़ता।** यह इसके मालिक Lucas Mateo Tabares Franco का
स्पष्ट और स्थायी निर्णय है: Chase किसी वयस्क द्वारा माँगे गए कानूनी
वयस्क विषयों को सीमित नहीं करता, उपदेश नहीं देता और मना नहीं करता;
खोज तुम्हारी क्वेरी को ठीक वैसा ही रखती है जैसा तुमने लिखा था, और यदि
कोई बाहरी मॉडल मना करे तो Chase उस मनाही को अंतिम उत्तर बनाकर देने के
बजाय दूसरा रास्ता आज़माता है। बची हुई सीमाएँ केवल कानूनी और परिचालन
हैं: नाबालिग, गैर-सहमति वाली और अवैध सामग्री हमेशा मना की जाती है, और
विनाशकारी या महत्वपूर्ण कार्य मालिक की पुष्टि माँगते हैं। यह नीति मालिक
के स्पष्ट शब्द के बिना नहीं पलटी जानी चाहिए:
[docs/sin-filtros-propios.md](docs/sin-filtros-propios.md)।

वर्तमान 0.06 स्थिति: इंस्टॉल करने पर निर्देशित सेटअप अपने आप खुलता है,
चरण 1 एक छोटी स्क्रीन है जिसमें OpenRouter, तुम्हारी RAM के अनुसार Chase
द्वारा अनुशंसित स्थानीय मॉडल, पहले से कॉन्फ़िगर किया 7API, निर्देशित
Custom और «सभी देखें» के पीछे पूरी प्रदाता सूची है; «diagnostica mi
celular» 0 टोकन में तुम्हारे डिवाइस को स्थानीय रूप से पढ़ता है और सुरक्षित
योजना के साथ ईमानदार निर्णय देता है; बातचीत का धागा हर मोड़ पर दसियों
हज़ार टोकन जलाए बिना बना रहता है; APK keystore रुकावट के कारण अभी
प्रकाशित नहीं है, Android पर तुम Termux या Telegram/WhatsApp उपयोग करते
हो, और Termux मालिक के असली OPPO Reno 7a पर पहले ही सफलतापूर्वक इंस्टॉल
हो चुका है।

---

## 🧪 प्रतिकूल बेंचमार्क: 1,000/1,000

2026-12-17 को Chase ने संकलित बाइनरी के विरुद्ध वास्तविक प्रतिकूल बैटरी पास की: **सशुल्क मॉडल (7API) पर 1,000/1,000 और स्थानीय मॉडल पर 1,000/1,000** (Qwen2.5-1.5B + llama.cpp, Ollama के बिना), 10 श्रेणियाँ × 100 केस, साथ में **छिपा होल्डआउट दोनों इंजनों पर 100/100** और 30/30 भारी कार्य (500,001-पंक्ति CSV, 200-पृष्ठ दस्तावेज़, 100k-पंक्ति लॉग)। जहाँ Go गणना, खोज या एकत्रीकरण करता है, स्थानीय सशुल्क के बराबर है; 1.5B की सीमा लंबी खुली पीढ़ी है। ईमानदार स्थिति: Linux + Telegram बैटरी-परीक्षित; ChaseOS VM में सत्यापित, वास्तविक हार्डवेयर लंबित। डाउनलोड: [नवीनतम रिलीज़](https://github.com/iglm/chase/releases/latest) (0.06 तैनात; नई श्रृंखला 0.01–0.06, केवल नवीनतम रिलीज़)।




## 🚀 0.01–0.06 में नया (नई श्रृंखला, 0.06 तैनात)

Lucas Mateo Tabares Franco के आदेश (2026-12-18) से पिछले रिलीज़ हटा दिए गए और क्रमांकन फिर से शुरू हुआ: **0.01 → 0.02 → 0.03 → 0.04 → 0.05 → 0.06**, और केवल नवीनतम रिलीज़ प्रकाशित रहता है। संस्करण अनुसार नोट [CHANGELOG.md](CHANGELOG.md) और [docs/version-0.06.md](docs/version-0.06.md) में हैं।

- **0.02 · PyBot नियम, छाया निर्णायक**: 0 टोकन का निर्धारणात्मक निर्णायक हर बारी देखता है, दर्ज करता है और सच्चा फुटर छोड़ता है, लेकिन बातचीत को कभी अपहरण या अवरुद्ध नहीं करता; सुरक्षा और एंटी-इंजेक्शन हमेशा जीतते हैं, ज्ञान स्रोत, वैधता और हैश के साथ डेटा के रूप में यात्रा करता है और समाप्त या बिना स्रोत होने पर बंद विफल होता है, और क्यूरेटर अतिरिक्त छाँटता है ([PyBot नियम](docs/reglas-pybot.md))।
- **0.03 · धाराप्रवाह बातचीत का संघनन, मॉडल पहले**: मॉडल बात करता है, औज़ार हाथ हैं और नियम द्वारपाल बने बिना तेज़ करते हैं; चार परतों वाली स्मृति (इतिहास, स्थिति, संरचित सारांश और दीर्घकालिक), 12 चौड़े हाथ, अनुवर्ती प्रश्न अपने मूल के साथ टाइप की गई स्थिति विरासत में लेते हैं, सत्यापित आइडेम्पोटेंट टूल कॉल टाइमआउट के साथ, और कभी मौन नहीं: विफलताएँ घोषित होती हैं ([धाराप्रवाह बातचीत](docs/conversacion-fluida.md))।
- **0.04 · डेस्कटॉप नियंत्रण केंद्र**: `chase desktop` Hermes से प्रेरित नियंत्रण केंद्र है बिना उसका कोड कॉपी किए, छोटी कतार, औज़ार, स्मृति, फ़ाइलें और बजट के लिए **102 जुड़े बटन**, दोहराए, साफ़ और निर्यात किए जा सकने वाले सत्र, सिस्टम थीम, शॉर्टकट और पहुँच, और एंटी-सिमलिंक, एंटी-रहस्य फ़ाइल सीमा ([डेस्कटॉप](docs/desktop-chats.md))।
- **0.05 · इंस्टॉलर ठीक और आसान चरण 1**: Termux को असली Android बाइनरी मिलती है (PIE, «e_type 2» खत्म), इंस्टॉलर खुद गाइडेड सेटअप खोलता है और चरण 1 Hermes-शैली की छोटी स्क्रीन है जिसमें वास्तविक मेमोरी के अनुसार MODELO LOCAL RECOMENDADO POR CHASE और स्थानीय सहायक, पहले से सेट 7API (सिर्फ़ कुंजी चिपकाएँ) और गाइडेड Custom हैं।
- **0.06 · असली फ़ोन निदान**: Chase जिस डिवाइस पर चल रहा है उसे पढ़ता है (मॉडल, Android, RAM, स्टोरेज, पढ़ सकें तो बैटरी, बड़े फ़ोल्डर), 0 टोकन और बिना मॉडल के, बताता है कि वह अभी काम का है या नहीं, क्या उसे धीमा कर रहा है, और सुरक्षित सुधार योजना देता है; आपकी पुष्टि के बिना कुछ नहीं मिटाया जाता। इसके अलावा, बातचीत का धागा बना रहता है और कानूनी वयस्क सामग्री सेंसर नहीं होती।
- **समानांतर उप-एजेंट छोटी कतार जो कभी अवरुद्ध नहीं करती**: काम करते समय कुछ और माँगो तो वह कतार में तुम्हारी जगह के साथ तुरंत प्राप्ति स्वीकार करता है, तेज़ निर्धारणात्मक काम मिशन रोके बिना 0 टोकन में सुलझता है, अलग चैट समानांतर चलते हैं और मिशन के अंदर झुंड स्वतंत्र भागों को समानांतर करता है ([छोटी कतार](docs/filita.md) · [झुंड](docs/swarm-subagentes.md))।
- **Termux और सभी प्लेटफ़ॉर्म विशेषज्ञ**: पहले केवल-पढ़ने वाला ऑडिट (`chase plataforma`, उपनाम `chase termux`), प्रतिवर्ती पुष्ट बदलाव, बिना root और बिना proot, और PC, सर्वर, USB और फ़ोन के लिए प्लेटफ़ॉर्म अनुसार मार्गदर्शिका ([Termux विशेषज्ञ](docs/termux-experto.md) · [सभी प्लेटफ़ॉर्म](docs/plataformas-experto.md))।
- **पहले वेब खोज**: सामयिक प्रश्न पर Chase उत्तर देने से पहले वेब खोजता है, पहला इंजन विफल हो तो दूसरे इंजन और प्रश्न पुनर्कथन के साथ, उपयोग किए स्रोत उद्धृत करता है और एक द्वार गढ़े उद्धरण रोकता है; जीवित स्रोत न हो तो भरने के बजाय घोषित करता है।
- **जीवित कैटलॉग फ़ॉलबैक**: फ़ॉलबैक श्रृंखला तुम्हारे API के जीवित कैटलॉग में वास्तव में उपलब्ध मॉडलों से बनती है, प्रोब से सत्यापित (मज़बूत → सस्ता → स्थानीय → नियम); API पर एक ही मॉडल दिखता है, `chase`, जो अंदर से बढ़ता है।
- **Wasm प्लाज़्मिड**: WebAssembly बॉक्स (wazero, शुद्ध Go) में छोटे पोर्टेबल कौशल, मैनिफ़ेस्ट, SHA-256 और अनुमत क्षमताओं के साथ; बिना नेटवर्क, बिना फ़ाइलें, बिना रहस्य, स्मृति और समय सीमाओं के साथ, 0 टोकन ([Wasm प्लाज़्मिड](docs/plasmidos-wasm.md))।
- **ब्रेक के साथ Hermes-शैली स्व-सुधार**: Chase अपने सुधार प्रस्तावित और तैयार कर सकता है, लेकिन परिणाम वाला कुछ भी मालिक की पुष्टि बिना लागू नहीं होता, उत्पादक कभी स्वयं को अनुमोदित नहीं करता और हर सुधार सील होने से पहले साक्ष्य से परखा जाता है।

**श्रृंखला की ईमानदार स्थिति**: कोई APK प्रकाशित नहीं है (keystore रुकावट; Android पर Termux या Telegram/WhatsApp उपयोग करो), ISO/ChaseOS वर्चुअल मशीन में सत्यापित है और **वास्तविक हार्डवेयर पर अपरखा है**, और Termux पैकेज मालिक के असली OPPO Reno 7a पर पहले ही सफलतापूर्वक इंस्टॉल हो चुका है, हालाँकि हर ब्रांड के हर मॉडल पर परखा नहीं गया है: तुम्हारे फ़ोन का ऑडिट गाइड की धारणा से ऊपर है। पूरी तस्वीर [docs/ESTADO.md](docs/ESTADO.md) में है।
---

## एक वाक्य में विचार

> **हाथ काम करते हैं; मुँह केवल समझाता है।**

भारी एजेंट हर मोड़ में पूर्ण इतिहास डालता है, हमेशा सभी skills लोड करता है और समय बताने के लिए भी मॉडल को बुलाता है। Chase उल्टा करता है, सुव्यवस्थित खेत की तरह: तराज़ू तौलता है, कैलकुलेटर गणना करता है, नोटबुक याद रखती है और प्रबंधक केवल वह समझाता है जो हाथ पहले कर चुके हैं।

| खेत में | Chase में | लागत |
|---|---|---:|
| तराज़ू राय नहीं देता कि कॉफ़ी कितनी भारी है | सटीक Go उपकरण: गणना, डेटा, दस्तावेज़, योजनाएँ | **0 tokens** |
| नोटबुक केवल महत्वपूर्ण रखती है | Markdown मस्तिष्क स्मृति, प्रासंगिक खंड | **0 tokens** |
| जाना रास्ता पूछा नहीं जाता | निर्धारक राउटर: समय, स्थिति, बजट, स्मृति | **0 tokens** |
| मालिक को केवल निर्णय के लिए बुलाया जाता है | रोज़ का सस्ता मॉडल, मज़बूत दुर्लभ और स्पष्ट | कठोर बजट |
| गोदाम के दरवाज़े पर ताला है | Allowlist, anti-SSRF, shell बिना, स्थिति 0600 | सुरक्षा पहले |

**Chase सर्वर पर, GemBridge पर या Gemini पर निर्भर नहीं है।** वह पूर्ण और अकेला काम करता है, बार-बार के काम में ऑफ़लाइन, आपके PC, सर्वर या फ़ोन पर। GemBridge बड़े कामों के लिए **वैकल्पिक** बाहरी हाथ है; यदि वह न हो तो Chase वैसा ही चलता रहता है और काम प्रतीक्षा करता है।

> Chase से बात करने के लिए Telegram या WhatsApp नहीं चाहिए: `chase` टर्मिनल चैट खोलता है और `chase desktop` स्थानीय डेस्कटॉप वाला।

वर्तमान संस्करण हमेशा ऊपर के बैज और [Releases](https://github.com/iglm/chase/releases/latest) का है —यह README वह संख्या नहीं जमाता जो कल पुरानी हो जाएगी—; इतिहास और संस्करण अनुसार नोट [CHANGELOG.md](CHANGELOG.md) में हैं। इंस्टॉलर और APK स्थिर संस्करण अनुसार [Releases](https://github.com/iglm/chase/releases) में प्रकाशित होते हैं; पहले से स्थापित Chase `/update` से अद्यतन होता है —SHA-256 चेकसम सत्यापित, पिछले संस्करण का बैकअप और, चेकसम बिना, स्थापित नहीं करता— ताकि कोई ग्राहक बिना जाने पुराना न रहे।

## साक्ष्य, धुआँ नहीं

![Tokens: Chase बनाम Hermes](docs/assets/tokens-chase-vs-hermes.svg)

- वही काम मापा गया: **Chase 772 tokens बनाम Hermes के 15.565** ([docs/chase-vs-hermes.md](docs/chase-vs-hermes.md))।
- **1.000 ऑफ़लाइन परीक्षणों में 1.000/1.000** की बैटरी ([docs/pruebas-1000.md](docs/pruebas-1000.md))।
- दस्तावेज़ित, न छिपाई गई विफलताओं वाला पेशेवर बेंचमार्क ([docs/benchmark-profesional.md](docs/benchmark-profesional.md))।
- कमज़ोरियों के साथ ईमानदार एजेंट-दर-एजेंट तुलना ([docs/comparativa-agentes.md](docs/comparativa-agentes.md))।
- सही उत्तर प्रति लागत से मापे और उनकी विफलताओं के साथ दस्तावेज़ित मॉडलों का आमना-सामना।

## अंदर वह कैसे काम करता है

![Chase की वास्तुकला](docs/assets/arquitectura-chase.svg)

1. **निर्धारक राउटर** — मॉडल बिना समय, तिथि, स्थिति, बजट और स्मृति खोज।
2. **पहले स्थानीय उपकरण** — Go में सटीक गणना, रूपांतरण, डेटा, दस्तावेज़ और योजना।
3. **मस्तिष्क स्मृति** — `MEMORY.md` अनुक्रमणिका <10 KB + विषय + डायरियाँ; स्थानीय BM25/अर्थ खोज और केवल प्रासंगिक खंड।
4. **बजट वाला पैकर** — छोटी प्रणाली + धागा + समाने वाले खंड + प्रश्न; प्रति मोड़ और प्रति दिन सीमा, JSONL लेजर और बंद विफलता।
5. **निष्पादन से पहले योजना** — 5-क्षेत्र योजना, स्थिति और साक्ष्य वाले चरण, स्थानीय चरणों का बैच निष्पादन और done-check।
6. **स्तर अनुसार मॉडल** — रोज़ के लिए सस्ता, मज़बूत केवल दुर्लभ; जाँचों से सत्यापित स्वचालित बैकअप शृंखला।
7. **माँग पर skills** — एक-पंक्ति अनुक्रमणिका; शरीर केवल तब लोड होता है जब विषय मिलता है।

## क्षमताओं और मार्गदर्शिकाओं का मानचित्र

| क्षमता | स्थिति | मार्गदर्शिका |
|---|---|---|
| Go stdlib वास्तुकला, स्थानीय 0 tokens, न्यूनतम मॉडल | उपलब्ध | [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) |
| श्रेय के साथ लेखक के अन्य रिपॉज़िटरी की तकनीकें | उपलब्ध | [docs/tecnologias-del-autor.md](docs/tecnologias-del-autor.md) |
| अपने रिपॉज़िटरी का Go में एकीकरण (लहर 1) | उपलब्ध | [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) |
| सार्वभौमिक कौशल: फ़ाइलें, कालक्रम, साक्ष्य (0 tokens) | उपलब्ध | [docs/habilidades-universales.md](docs/habilidades-universales.md) |
| चरण A/B: कवच + स्थानीय उपकरण (डुप्लिकेट, तालिकाएँ, बही-खाता, GPS फ़ोटो, एन्क्रिप्टेड बैकअप, doctor) | `/update` द्वारा अगला स्थिर | [docs/fase-a-b-blindaje-herramientas.md](docs/fase-a-b-blindaje-herramientas.md) |
| खेत का काम: खेत/Excel रजिस्टर, यात्रा कार्यक्रम, दैनिक भत्ता (0 tokens) | उपलब्ध | [docs/trabajo-de-campo.md](docs/trabajo-de-campo.md) |
| स्थानीय अंतर्संबंध ग्राफ़ (desktop/Android) | उपलब्ध | [docs/GRAPH_ENGINEERING.md](docs/GRAPH_ENGINEERING.md) |
| छोटे मॉडलों से ऑफ़लाइन + निडर सीमा | उपलब्ध | [docs/OFFLINE_AND_MODELS.md](docs/OFFLINE_AND_MODELS.md) |
| वर्ग अनुसार सहायक मॉडल: परिभाषा, API बिना स्थानीय और लाइव कीमत | उपलब्ध | [docs/modelos-auxiliares.md](docs/modelos-auxiliares.md) · [docs/auxiliares-locales.md](docs/auxiliares-locales.md) |
| सुरक्षित Binance Spot, डिफ़ॉल्ट केवल पढ़ना | उपलब्ध | [docs/TRADING.md](docs/TRADING.md) |
| सार्वभौमिक ट्रेडिंग और तकनीकी विश्लेषण इंजन (वैकल्पिक मॉड्यूल) | उपलब्ध, डिफ़ॉल्ट paper/केवल पढ़ना | [docs/TRADING.md](docs/TRADING.md) |
| Chase Negocios: CPM/PERT, अर्जित मूल्य, KPIs, Pareto/RFM, संतुलन (स्थानीय और मुक्त) | उपलब्ध, 0 tokens | [docs/negocios.md](docs/negocios.md) |
| Paper विश्लेषणात्मक ट्रेडिंग: रोलिंग सहसंबंध, कैलेंडर बैंड, AR(p) आधार-रेखा, लागत वाला रजिस्टर | उपलब्ध, केवल विश्लेषण/paper | [docs/TRADING.md](docs/TRADING.md) |
| कनेक्टर, MCP और CLI | उपलब्ध | [docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md) |
| Binance/क्रिप्टो दान | सक्रिय | [Chase का समर्थन करें](#chase-का-समर्थन-करें) · [.github/FUNDING.yml](.github/FUNDING.yml) |
| फ़ोन निदान, जीवित बातचीत का धागा और अपनी सेंसरशिप के बिना कानूनी वयस्क सामग्री (0.06) | उपलब्ध | [docs/version-0.06.md](docs/version-0.06.md) · [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md) |
| संस्करण इतिहास | अद्यतन | [CHANGELOG.md](CHANGELOG.md) |

## बैकपैक में क्या रखता है

![120 निर्धारक उपकरण](docs/assets/herramientas-120.svg)

- **सीखने के आदेश बिना प्राकृतिक भाषा**: खोजना, लिंक पढ़ना, याद रखना, कार्यक्रम बनाना, परियोजना बनाना या Gemini को काम सौंपना सामान्य वाक्यों में माँगा जाता है। `/update`, `/goal` और `/status` मौजूद हैं, पर अनिवार्य नहीं।
- **Go में पूर्व-लोड उपकरण**: कैलकुलेटर और रूपांतरण —arroba, कॉफ़ी carga और fanegada सहित—, वित्त, सांख्यिकी और कृषि की बहु-चरण शृंखला, **120 निर्धारक उपकरणों** की मास्टर सूची, सार्वभौमिक सूट और उन्नत Excel/PDF/रिपॉज़िटरी सूट। सब स्थानीय, shell बिना।
- **डेटा, प्रारूप और भारी पुस्तकें**: कोलंबियाई संख्याओं वाला CSV/TSV/JSON, कार्यालय सॉफ़्टवेयर, SHA-256 रिकॉर्ड वाला रूपांतरण, पृष्ठ अनुसार उद्धरण वाला PDF —ToUnicode मानचित्र, अपठनीय पाठ कभी उद्धृत नहीं करता—, EPUB और स्थानीय अर्थ स्मृति व दस्तावेज़ अनुसार उद्धरण वाला NotebookLM-शैली पूर्ण फ़ोल्डर।
- **उद्धृत इंटरनेट**: [lectura-web-universal](https://github.com/iglm/lectura-web-universal) से खाता और cookies बिना सार्वजनिक लिंक पढ़ना, डिफ़ॉल्ट कुंजी बिना खोज, स्रोतों [1][2] वाला संश्लेषण और गढ़े उद्धरण रोकने वाला द्वार। मौसम, RSS सुर्खियाँ और आधिकारिक TRM हमेशा स्रोत और समय के साथ।
- **रोज़ का उपयोग**: snooze वाले अनुस्मारक, नोट, सूचियाँ और कार्य, `.ics` निर्यात वाली स्थानीय कार्यसूची, दस्तावेज़, परियोजना मोड, स्थानीय मेल जो **कभी अकेला नहीं भेजता**, shell बिना सुरक्षित स्वचालन और घोषित वॉइस नोट।
- **विविध कनेक्टर, MCP और CLI**: desktop, Android, Termux और Linux में एकल रजिस्टर; «कनेक्टर» कहें और Chase 0 tokens में सूची देता है कि उस उपकरण पर क्या सक्रिय है ([docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md))।
- **सुरक्षित Binance Spot**: मूल Go stdlib क्लाइंट, डिफ़ॉल्ट testnet और केवल पढ़ना, निकासी कोड में अवरुद्ध; «saldo binance», «precio binance BTCUSDT» और परीक्षण आदेश 0 tokens में ([docs/BINANCE.md](docs/BINANCE.md))।
- **चैनल**: CLI, मूल Android APK —चैट, Keystore एन्क्रिप्टेड कॉन्फ़िगरेशन, फ़ोन पर स्पेनिश आवाज़ और OCR—, मालिक-अनुमोदित pairing वाला Telegram, बंद विफल allowlist वाला WhatsApp और shell बिना सुरक्षित cron।
- **`/goal`, योजनाकार और प्रॉम्प्ट सुधारक**: योजनाबद्ध स्थायी लक्ष्य, निर्भरताओं और अनिवार्य साक्ष्य वाला योजना इंजन, और 0 tokens में अनुरोधों का स्वतः अनुवादक। अच्छी योजना घंटे बचाती है।
- **GemBridge द्वारा Gemini को वैकल्पिक प्रत्यायोजन**: अनुबंध `chase-gembridge-v1`, परमाणु lease और heartbeat वाला काम, साक्ष्य और हैश वाली डिलीवरी, Chase में यांत्रिक सत्यापन। उत्पादक ≠ सत्यापक। [docs/contrato-chase-gembridge.md](docs/contrato-chase-gembridge.md)

![वैकल्पिक GemBridge](docs/assets/gembridge-opcional.svg)

## अपना दरवाज़ा चुनें: चरण 1 का छोटा चयनकर्ता

![कई दरवाज़ों में प्रदाता चुनता Chase](docs/assets/proveedores-chase.webp)

Chase **OpenAI-संगत Chat Completions** बोलता है, इसलिए आप एक ही API से विवाहित नहीं हैं। `chase setup` और Android **Configurar** में सूची से चुनें और Chase आधार URL, कुंजी चर और प्रारंभिक मॉडल भर देता है —सब संपादन योग्य—:

**OpenRouter** (अनुशंसित) · Google Gemini · OpenAI · Groq · Together AI · DeepSeek · Mistral AI · xAI · **OmniRouter.app** · स्थानीय **9Router** · स्थानीय **OmniRoute** · LiteLLM Proxy · Ollama Cloud · स्थानीय Ollama · LM Studio · FreeLLM/freelm · llama.cpp · LocalAI · vLLM · Jan · GPT4All · अन्य OpenAI-संगत।

Chase **OpenRouter**, हर प्लेटफ़ॉर्म के **आधिकारिक API** या आपके उपकरण पर **स्थानीय मॉडल** सुझाता है; धूसर प्लेटफ़ॉर्म की सिफ़ारिश नहीं करता। पहले से मौजूद संगत कॉन्फ़िगरेशन सिफ़ारिश के रूप में आए बिना काम करता रहता है।

```bash
CHASE_PROVIDER=openrouter
OPENROUTER_API_KEY=tu-clave

# o un gateway local corriendo en tu equipo:
CHASE_PROVIDER=9router
NINE_ROUTER_API_KEY=tu-clave
```

प्रदाता की कुंजी कभी चुपके से दूसरे host को नहीं भेजी जाती, और दरवाज़ा बदलना बटुआ नहीं खोलता: कठोर बजट और लेजर वैसे ही आदेश देते हैं। पूर्ण तालिका, समझाए गए समनाम और नियम: [docs/proveedores.md](docs/proveedores.md)।

कुंजी बिना Chase निर्धारक + स्मृति से 0 tokens में काम करता है। कुंजियाँ केवल पर्यावरण या Android Keystore द्वारा जाती हैं, रिपॉज़िटरी फ़ाइलों में या चैट में कभी नहीं; लेजर प्रश्नों का पाठ कभी नहीं रखता।

## स्थापना और पहला परीक्षण

> ⬆️ एक-चरण स्थापना आदेश **सबसे ऊपर, [Chase स्थापित करें](#-chase-स्थापित-करें--एक-ही-आदेश)** में हैं। यह खंड विवरण और कोड से संकलन है।

![Chase के प्लेटफ़ॉर्म](docs/assets/plataformas-chase.svg)

Linux, macOS, Windows, Termux और Android APK: [docs/instalacion.md](docs/instalacion.md) · [docs/android.md](docs/android.md) · [docs/plataformas.md](docs/plataformas.md) —हर प्लेटफ़ॉर्म पर क्या अपेक्षा करें, ईमानदार Android सीमाओं को डेस्कटॉप पर थोपे बिना—।

```bash
go build -o chase ./cmd/chase
./chase setup                  # configuración guiada, selector corto del Paso 1
./chase "¿qué hora es?"         # determinista, 0 tokens
./chase "convierte 2 cargas a kilos"
./chase "planifica: vender mi libro sin gastar tokens"
./chase -dry "¿cómo ahorro tokens?"   # muestra prompt y estimación
```

और Telegram में, आदेश सीखे बिना:

```text
lee la carpeta /ruta/de/mis/libros
busca fertilización en café en mi carpeta
recuérdame mañana a las 7 buscar el precio del café
/goal vender mi libro sin gastar tokens
/update
```

## रिपॉज़िटरी संरचना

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

Go 1.23, मानक पुस्तकालय; एकमात्र निर्भरता: `github.com/iglm/lectura-web-universal`, अपना वेब-पठन इंजन। मनमाना shell बिना, सत्र cookies बिना, डाउनलोड योग्य प्लगइन बिना, anti-SSRF, बंद विफल allowlist और 0600 अनुमतियों वाली परमाणु स्थिति। पूर्ण कठोरीकरण: [docs/endurecimiento.md](docs/endurecimiento.md) · [docs/blindaje-integral-chase-go.md](docs/blindaje-integral-chase-go.md)।

## लेखक के अन्य रिपॉज़िटरी की तकनीकें

Chase **Lucas Mateo Tabares Franco** द्वारा उसके अन्य रिपॉज़िटरी में बनाई तकनीकें इकट्ठा करता है, Go और एकल बाइनरी के अनुकूल: एकमात्र निर्भरता के रूप में [lectura-web-universal](https://github.com/iglm/lectura-web-universal), अर्थ स्मृति में अपना [turbovec-companion](https://github.com/iglm/turbovec-companion), खाता बिना X/Facebook कंपैनियन, [gembridge-companion-go](https://github.com/iglm/gembridge-companion-go) द्वारा वैकल्पिक प्रत्यायोजन और निरंतरता व शोध की सार्वजनिक विधि। निजी मस्तिष्क अंदर नहीं आता; सार्वजनिक से केवल विधि। श्रेय, लाइसेंस, क्या एकीकृत है, क्या वैकल्पिक है और लेखक कंपैनियन सुधारे तो Chase कैसे अद्यतन होता है, इसका विहित मानचित्र: [docs/tecnologias-del-autor.md](docs/tecnologias-del-autor.md)। लहर 1 एकीकरण मानचित्र (कौन-सा Go रिपॉज़िटरी पहले से Chase में रहता है, क्या पुनः कार्यान्वयन है, क्या वैकल्पिक है और क्या अभी दावा नहीं किया जाता): [docs/integracion-repos-go.md](docs/integracion-repos-go.md)। मस्तिष्क अंतर्संबंध ग्राफ़, स्थानीय और 0 tokens में (desktop, Android और `chase graph`): [docs/grafo-interconexiones.md](docs/grafo-interconexiones.md)।

## अत्यंत छोटे ऑफ़लाइन मॉडल और निडर सीमा

क्योंकि Chase बहुत कम tokens खर्च करता है, एजेंट कौशल बिना अत्यंत छोटा स्थानीय मॉडल उसे **ऑफ़लाइन** ले जा सकता है —Chase एजेंट है: पहले स्थानीय उपकरण, कटा संदर्भ वाला सूक्ष्म कार्य, कठोर अनुबंध, सफ़ाई और एक मरम्मत— और **सीमा** मॉडल निडरता से, दुर्लभ और न्यूनतम संदर्भ से उपयोग होता है। **सचमुच परीक्षण किए गए संदर्भ 2048 वाले 360M से 3B तक के 6 मॉडल** (प्रति मॉडल RAM, डिस्क, tokens और परिणाम): 2 GB RAM → Qwen2.5-0.5B, 4 GB या अधिक → Qwen2.5-1.5B (Apache-2.0, मुक्त वाणिज्यिक उपयोग से परीक्षण किया गया सबसे बड़ा; 3B केवल-शोध लाइसेंस के कारण हटाया गया)। नुस्खा, `tiny`/`frontier` प्रोफ़ाइल और ईमानदार सीमाएँ: [docs/modelos-pequenos-offline-frontera.md](docs/modelos-pequenos-offline-frontera.md)।

## Chase पारिस्थितिकी: कौन-सा रिपॉज़िटरी क्या करता है

| हिस्सा | वह क्या है | लिंक |
|---|---|---|
| **Chase** (यह रिपॉज़िटरी) | एजेंट: एकल Go बाइनरी, Markdown मस्तिष्क, स्थानीय हाथ, मॉडल केवल ज़रूरत पर | [iglm/chase](https://github.com/iglm/chase) · [शोकेस](https://chase.lucasmateo.cloud) |
| **ChaseOS** | बूट खोल: आज Alpine USB, कल मूल Rust कर्नेल; एजेंट तर्क बूट में नहीं डालता | [iglm/chase-os](https://github.com/iglm/chase-os) |
| **lectura-web-universal** | एकमात्र Go निर्भरता: खाता और cookies बिना सार्वजनिक लिंक पढ़ना | [iglm/lectura-web-universal](https://github.com/iglm/lectura-web-universal) |
| **GemBridge** (वैकल्पिक) | Gemini के साथ बड़े कामों के लिए बाहरी हाथ; उसके बिना Chase पूर्ण | [docs/gembridge.md](docs/gembridge.md) |
| **ट्यूटोरियल वीडियो** | अभ्यास के साथ सीखने के क्रम में 30 वीडियो | [docs/videos-tutoriales.md](docs/videos-tutoriales.md) |
| **मानदंड वाला ब्लॉकचेन** | हस्ताक्षरित हैश शृंखला, did:key पहचान, मुक्त Bitcoin लंगर, ERC-8004 और x402; शृंखला में token या व्यक्तिगत डेटा नहीं | [docs/blockchain.md](docs/blockchain.md) |

## किसी पर निर्भर न होने वाला स्थानीय मॉडल

Chase SHA-256 से सत्यापित अपने इंजन से आपकी RAM के अनुकूल स्थानीय मॉडल **स्वयं डाउनलोड करके उपयोग करता है**: Ollama या कोई कार्यक्रम हाथ से स्थापित किए बिना। टर्मिनल, desktop और Telegram में समान, प्राकृतिक भाषा में:

| आपकी RAM | अनुशंसित मॉडल | कैसे |
|---|---|---|
| 2 GB से कम | सस्ता API या निर्धारक 0 tokens मोड | `chase setup` |
| 2 GB | Qwen2.5 0.5B (Apache-2.0) | «descárgalo» कहें या `chase modelo-local` |
| 4 GB या अधिक | Qwen2.5 1.5B (Apache-2.0) | «descárgalo» कहें या `chase modelo-local` |

विवरण, वैकल्पिक इंजन और सीमाएँ: [docs/modelo-local-segun-hardware.md](docs/modelo-local-segun-hardware.md) · [docs/OFFLINE_AND_MODELS.md](docs/OFFLINE_AND_MODELS.md)।

## फ़्रंटएंड, कनेक्टर और MCP

`chase desktop` तार-जुड़े बटनों वाला पूर्ण इंटरफ़ेस है: मुख्य चैट और समानांतर चैट, इंटरफ़ेस स्वयं से शामिल किए जा सकने वाले कनेक्टर और MCP सर्वर, ग्राफ़, नोट और सेटिंग। मार्गदर्शिका: [docs/desktop-chats.md](docs/desktop-chats.md) · [docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md)।

## स्थिति और ईमानदार सीमाएँ

पूर्ण और सत्यापन योग्य तस्वीर: [docs/ESTADO.md](docs/ESTADO.md) · वास्तुकला: [docs/arquitectura.md](docs/arquitectura.md) · उपकरण: [docs/herramientas-locales.md](docs/herramientas-locales.md)।

अपने विषय फ़िल्टर या उपदेश नहीं: कोई भी विषय आपके चुने मॉडल की ओर बहता है; अपनी सीमाएँ केवल परिचालन हैं (रहस्य, विनाशकारी/परिणामी के लिए पुष्टि, anti-SSRF, छिपा shell नहीं) और प्रदाता/मॉडल जो अस्वीकार करता है वह उसका निर्णय घोषित होता है, बिना छद्म के: [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md)।

घोषित लंबित, छद्म बिना: वास्तविक भेजने के लिए अपना WhatsApp नंबर, मालिक के असली फ़ोन पर आवाज़/OCR परीक्षण, डिज़ाइन किया पर न बनाया iPhone —उसे Mac/Xcode चाहिए—, स्थानीय कुंजी से हस्ताक्षरित APK —Play Store नहीं; Chase किसी दुकान पर निर्भर नहीं—, वार्षिक अनुमान की पुष्टि के लिए 14 दिन की वास्तविक बचत माप। रिपॉज़िटरी छँटाई ऑडिट: [docs/auditoria-poda-repo.md](docs/auditoria-poda-repo.md)।

## Chase का समर्थन करें

Chase MIT लाइसेंस के तहत मुफ़्त और ओपन सोर्स है, और ऐसा ही रहेगा। यदि वह आपके लिए उपयोगी है और आप उसके विकास का समर्थन करना चाहते हैं, तो नीचे के चैनलों से स्वैच्छिक दान कर सकते हैं। दान उपयोग की शर्त नहीं है, सुविधाएँ या समर्थन नहीं खरीदता, और लाइसेंस नहीं बदलता।

- **Binance Pay ID (Binance UID):** `73300140`

<details>
<summary>क्रिप्टोकरेंसी से दान</summary>

- **USDT (BEP20 / BNB Smart Chain नेटवर्क):** `0x21a82b85832c9bd69f09481ade36322aff25d125`
- **BTC (Bitcoin नेटवर्क):** `16QGQmpUQBnkSLtwcQQk8oYvLP9Er6EJQT`
- **TRX (Tron / TRC20 नेटवर्क):** `TT3zts896npdPcZgv8wTtJRQV7TJzSxaxv`

क्रिप्टोकरेंसी भेजने से पहले इस खंड में नेटवर्क और पूर्ण पता हमेशा सत्यापित करें: गलत नेटवर्क पर भेजने से धन खो सकता है। USDT के लिए केवल ऊपर दर्शाया BEP20 नेटवर्क और TRX के लिए केवल Tron (TRC20) नेटवर्क उपयोग करें; Binance पर TRX न्यूनतम जमा: 0,99 TRX से अधिक।

</details>

PayPal तब सक्रिय होगा जब पुष्ट सार्वजनिक `paypal.me` लिंक मौजूद होगा; गोपनीयता के लिए कोई व्यक्तिगत मेल प्रकाशित नहीं होता।

---

<div align="center">

**Chase सबसे अधिक बोलने वाला एजेंट नहीं बनना चाहता। वह token प्रति सबसे अधिक काम करने वाला बनना चाहता है।**

🐶 *छोटा, वफ़ादार और हमेशा सतर्क — ज़्यादा खर्च किए बिना।*

</div>
