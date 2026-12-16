package router

// Main deterministic messages in every setup language. Spanish and
// English keep their full original texts in router.go; the other
// languages get the same main messages (greeting, help, thanks,
// goodbye, unknown command, time/date, budget, memory) translated,
// so choosing a language in `chase setup` is visible in chat at
// 0 tokens, not only in the installer. Detailed status/identity
// remain es/en (English fallback for other languages).

type mainMessages struct {
	greeting, help, thanks, bye, unknown, empty string
	timePrefix, datePrefix, budget, memoryNone  string
	memoryHead                                  string
}

var localizedMain = map[string]mainMessages{
	"pt": {"Olá! Sou o Chase 🐶, seu agente leve: pequeno, fiel e cuidadoso com os tokens. Pergunte o que precisar — saudações, hora, estado e busca na memória custam 0 tokens. Tente /status ou /help.",
		"Sou o Chase 🐶. O frequente eu respondo sozinho, com 0 tokens:\n• /status — estado real: modelo, tokens de hoje, memória\n• «que modelo você é?» — identidade e modelo configurado\n• «que horas são?» / «que dia é hoje?»\n• «busca quem é…» — web citada, sem comandos para aprender\n• cole qualquer link — eu leio (X/Facebook também, 0 tokens)\n• «lembra-me amanhã às 7…» — cron seguro\n• «busca: <tema>» — só memória cerebro\nO resto vai ao modelo só com os fragmentos relevantes e orçamento fechado de tokens.",
		"De nada! 🐶 O que precisar, pergunte: o frequente custa 0 tokens.", "Até logo! 🐶 Fico aqui, atento e sem queimar tokens.",
		"Esse comando ainda não conheço: /%s 🐶. Tente /help ou /status, que custam 0 tokens.",
		"Sou o Chase 🐶. Pergunte em palavras normais: tente /help, «que horas são?» ou cole um link.",
		"São ", "Hoje é ", "Tokens hoje: %d de %d (%.0f%%). O frequente custa 0 e o aberto vai com orçamento fechado.",
		"Não encontrei nada na memória sobre: ", "Isto encontrei na memória:\n"},
	"fr": {"Bonjour ! Je suis Chase 🐶, votre agent léger : petit, fidèle et économe en tokens. Demandez ce qu'il vous faut — salutations, heure, état et recherche en mémoire coûtent 0 token. Essayez /status ou /help.",
		"Je suis Chase 🐶. Le fréquent, je le réponds moi-même, à 0 token :\n• /status — état réel : modèle, tokens du jour, mémoire\n• « quel modèle es-tu ? » — identité et modèle configuré\n• « quelle heure est-il ? » / « quel jour sommes-nous ? »\n• « cherche qui est… » — web cité, sans commandes à apprendre\n• collez un lien — je le lis (X/Facebook aussi, 0 token)\n• « rappelle-moi demain à 7 h… » — cron sûr\n• « cherche : <sujet> » — mémoire cerebro seulement\nLe reste va au modèle avec les seuls fragments pertinents et un budget fermé de tokens.",
		"Avec plaisir ! 🐶 Demandez ce qu'il vous faut : le fréquent coûte 0 token.", "À bientôt ! 🐶 Je reste là, attentif et sans brûler de tokens.",
		"Je ne connais pas encore cette commande : /%s 🐶. Essayez /help ou /status, à 0 token.",
		"Je suis Chase 🐶. Demandez en mots normaux : essayez /help, « quelle heure est-il ? » ou collez un lien.",
		"Il est ", "Aujourd'hui, c'est le ", "Tokens aujourd'hui : %d sur %d (%.0f%%). Le fréquent coûte 0, l'ouvert suit un budget fermé.",
		"Rien trouvé en mémoire sur : ", "Voici ce que j'ai trouvé en mémoire :\n"},
	"de": {"Hallo! Ich bin Chase 🐶, dein leichter Agent: klein, treu und sparsam mit Tokens. Frag, was du brauchst — Grüße, Uhrzeit, Status und Gedächtnissuche kosten 0 Tokens. Versuch /status oder /help.",
		"Ich bin Chase 🐶. Das Häufige beantworte ich selbst, mit 0 Tokens:\n• /status — echter Status: Modell, Tokens heute, Gedächtnis\n• «welches Modell bist du?» — Identität und konfiguriertes Modell\n• «wie spät ist es?» / «welcher Tag ist heute?»\n• «suche, wer … ist» — Web mit Quellen, keine Befehle zu lernen\n• füge einen Link ein — ich lese ihn (auch X/Facebook, 0 Tokens)\n• «erinnere mich morgen um 7 …» — sicheres Cron\n• «suche: <Thema>» — nur Cerebro-Gedächtnis\nDer Rest geht mit nur den relevanten Fragmenten und festem Token-Budget ans Modell.",
		"Gern geschehen! 🐶 Frag einfach: Das Häufige kostet 0 Tokens.", "Bis bald! 🐶 Ich bleibe hier, aufmerksam und ohne Tokens zu verbrennen.",
		"Diesen Befehl kenne ich noch nicht: /%s 🐶. Versuch /help oder /status, beide kosten 0 Tokens.",
		"Ich bin Chase 🐶. Frag in normalen Worten: Versuch /help, «wie spät ist es?» oder füge einen Link ein.",
		"Es ist ", "Heute ist ", "Tokens heute: %d von %d (%.0f%%). Das Häufige kostet 0, Offenes läuft mit festem Budget.",
		"Nichts im Gedächtnis gefunden zu: ", "Das habe ich im Gedächtnis gefunden:\n"},
	"it": {"Ciao! Sono Chase 🐶, il tuo agente leggero: piccolo, fedele e attento ai token. Chiedi ciò che ti serve — saluti, ora, stato e ricerca in memoria costano 0 token. Prova /status o /help.",
		"Sono Chase 🐶. Le cose frequenti le rispondo da solo, con 0 token:\n• /status — stato reale: modello, token di oggi, memoria\n• «che modello sei?» — identità e modello configurato\n• «che ora è?» / «che giorno è oggi?»\n• «cerca chi è…» — web citato, senza comandi da imparare\n• incolla un link — lo leggo (anche X/Facebook, 0 token)\n• «ricordami domani alle 7…» — cron sicuro\n• «cerca: <tema>» — solo memoria cerebro\nIl resto va al modello solo con i frammenti rilevanti e un budget chiuso di token.",
		"Prego! 🐶 Chiedi pure: le cose frequenti costano 0 token.", "A presto! 🐶 Resto qui, attento e senza bruciare token.",
		"Questo comando non lo conosco ancora: /%s 🐶. Prova /help o /status, costano 0 token.",
		"Sono Chase 🐶. Chiedi con parole normali: prova /help, «che ora è?» o incolla un link.",
		"Sono le ", "Oggi è il ", "Token oggi: %d di %d (%.0f%%). Il frequente costa 0 e l'aperto va con budget chiuso.",
		"Non ho trovato nulla in memoria su: ", "Questo ho trovato in memoria:\n"},
	"nl": {"Hallo! Ik ben Chase 🐶, je lichte agent: klein, trouw en zuinig met tokens. Vraag wat je nodig hebt — begroetingen, tijd, status en geheugen zoeken kosten 0 tokens. Probeer /status of /help.",
		"Ik ben Chase 🐶. Het frequente beantwoord ik zelf, met 0 tokens:\n• /status — echte status: model, tokens van vandaag, geheugen\n• «welk model ben je?» — identiteit en geconfigureerd model\n• «hoe laat is het?» / «welke dag is het vandaag?»\n• «zoek wie … is» — web met bronnen, geen commando's te leren\n• plak een link — ik lees hem (ook X/Facebook, 0 tokens)\n• «herinner me morgen om 7 …» — veilige cron\n• «zoek: <onderwerp>» — alleen cerebro-geheugen\nDe rest gaat naar het model met alleen de relevante fragmenten en een vast tokenbudget.",
		"Graag gedaan! 🐶 Vraag maar: het frequente kost 0 tokens.", "Tot ziens! 🐶 Ik blijf hier, oplettend en zonder tokens te verbranden.",
		"Dat commando ken ik nog niet: /%s 🐶. Probeer /help of /status, die kosten 0 tokens.",
		"Ik ben Chase 🐶. Vraag in gewone woorden: probeer /help, «hoe laat is het?» of plak een link.",
		"Het is ", "Vandaag is het ", "Tokens vandaag: %d van %d (%.0f%%). Het frequente kost 0 en open vragen hebben een vast budget.",
		"Niets in het geheugen gevonden over: ", "Dit vond ik in het geheugen:\n"},
	"ru": {"Привет! Я Chase 🐶, твой лёгкий агент: маленький, верный и бережный к токенам. Спрашивай, что нужно, — приветствия, время, статус и поиск в памяти стоят 0 токенов. Попробуй /status или /help.",
		"Я Chase 🐶. Частое я отвечаю сам, за 0 токенов:\n• /status — реальный статус: модель, токены сегодня, память\n• «какая ты модель?» — личность и настроенная модель\n• «который час?» / «какой сегодня день?»\n• «найди, кто такой…» — веб с источниками, без команд\n• вставь ссылку — я прочитаю (X/Facebook тоже, 0 токенов)\n• «напомни завтра в 7…» — безопасный cron\n• «найди: <тема>» — только память cerebro\nОстальное идёт модели только с нужными фрагментами и закрытым бюджетом токенов.",
		"Пожалуйста! 🐶 Спрашивай: частое стоит 0 токенов.", "До встречи! 🐶 Я здесь, внимательный и не жгу токены.",
		"Эту команду я ещё не знаю: /%s 🐶. Попробуй /help или /status, они стоят 0 токенов.",
		"Я Chase 🐶. Спрашивай обычными словами: попробуй /help, «который час?» или вставь ссылку.",
		"Сейчас ", "Сегодня ", "Токенов сегодня: %d из %d (%.0f%%). Частое стоит 0, открытое идёт с закрытым бюджетом.",
		"В памяти ничего не нашёл про: ", "Вот что нашёл в памяти:\n"},
	"zh": {"你好！我是 Chase 🐶，你的轻量代理：小巧、忠诚、珍惜令牌。尽管问——问候、时间、状态和记忆搜索都花 0 令牌。试试 /status 或 /help。",
		"我是 Chase 🐶。常见问题我自己回答，0 令牌：\n• /status — 真实状态：模型、今日令牌、记忆\n• 「你是什么模型？」— 身份和已配置模型\n• 「现在几点？」/「今天几号？」\n• 「搜索谁是…」— 带引用的网络搜索，不用学命令\n• 粘贴任何链接——我来读（X/Facebook 也可以，0 令牌）\n• 「明天 7 点提醒我…」— 安全 cron\n• 「搜索：<主题>」— 只查 cerebro 记忆\n其余问题只带相关片段和固定令牌预算发给模型。",
		"不客气！🐶 尽管问：常见问题花 0 令牌。", "再见！🐶 我在这里，专注且不烧令牌。",
		"这个命令我还不认识：/%s 🐶。试试 /help 或 /status，都花 0 令牌。",
		"我是 Chase 🐶。用平常的话问我：试试 /help、「现在几点？」或粘贴链接。",
		"现在是 ", "今天是 ", "今日令牌：%d / %d（%.0f%%）。常见问题花 0，开放问题有固定预算。",
		"记忆里没找到关于这些的内容：", "我在记忆里找到了这些：\n"},
	"ja": {"こんにちは！Chase 🐶 です。あなたの軽量エージェント：小さく、忠実で、トークンを大切にします。挨拶、時刻、状態、メモリ検索は 0 トークンです。/status や /help を試してください。",
		"Chase 🐶 です。よくあることは自分で答えます、0 トークン：\n• /status — 実際の状態：モデル、今日のトークン、メモリ\n• 「どのモデル？」— 身元と設定済みモデル\n• 「今何時？」/「今日は何日？」\n• 「…が誰か検索して」— 引用付きウェブ、コマンド不要\n• リンクを貼ってください — 読みます（X/Facebook も、0 トークン）\n• 「明日7時に思い出させて…」— 安全な cron\n• 「検索：<テーマ>」— cerebro メモリのみ\n残りは関連断片だけと固定トークン予算でモデルへ送ります。",
		"どういたしまして！🐶 どうぞ聞いてください。よくあることは 0 トークンです。", "またね！🐶 ここで待っています。トークンは燃やしません。",
		"そのコマンドはまだ知りません：/%s 🐶。/help か /status を試してください。どちらも 0 トークンです。",
		"Chase 🐶 です。普通の言葉で聞いてください：/help、「今何時？」、またはリンクを貼ってください。",
		"今は ", "今日は ", "今日のトークン：%d / %d（%.0f%%）。よくあることは 0、開かれた質問は固定予算です。",
		"メモリに見つかりませんでした：", "メモリで見つけました：\n"},
	"km": {"សួស្តី! ខ្ញុំ Chase 🐶 ភ្នាក់ងារស្រាលរបស់អ្នក៖ តូច ស្មោះត្រង់ និងសន្សំ token។ សួរអ្វីក៏បាន — ការសួរសុខទុក្ខ ម៉ោង ស្ថានភាព និងការស្វែងរកការចងចាំ ចំណាយ 0 token។ សាក /status ឬ /help។",
		"ខ្ញុំ Chase 🐶។ រឿងញឹកញាប់ខ្ញុំឆ្លើយខ្លួនឯង 0 token៖\n• /status — ស្ថានភាពពិត៖ ម៉ូដែល token ថ្ងៃនេះ ការចងចាំ\n• «អ្នកជាម៉ូដែលអ្វី?» — អត្តសញ្ញាណ និងម៉ូដែលដែលបានកំណត់\n• «ម៉ោងប៉ុន្មាន?» / «ថ្ងៃនេះថ្ងៃអ្វី?»\n• «ស្វែងរកថាអ្នកណា…» — គេហទំព័រមានប្រភព មិនចាំបាច់ពាក្យបញ្ជា\n• បិទភ្ជាប់តំណ — ខ្ញុំអាន (X/Facebook ក៏បាន 0 token)\n• «រំលឹកខ្ញុំស្អែកម៉ោង 7…» — cron សុវត្ថិភាព\n• «ស្វែងរក៖ <ប្រធានបទ>» — ការចងចាំ cerebro តែប៉ុណ្ណោះ\nនៅសល់ផ្ញើទៅម៉ូដែលជាមួយតែបំណែកពាក់ព័ន្ធ និងថវិកា token កំណត់។",
		"មិនអីទេ! 🐶 សួរមក៖ រឿងញឹកញាប់ចំណាយ 0 token។", "ជួបគ្នាពេលក្រោយ! 🐶 ខ្ញុំនៅទីនេះ យកចិត្តទុកដាក់ និងមិនដុត token។",
		"ពាក្យបញ្ជានោះខ្ញុំមិនទាន់ស្គាល់៖ /%s 🐶។ សាក /help ឬ /status ចំណាយ 0 token។",
		"ខ្ញុំ Chase 🐶។ សួរជាពាក្យធម្មតា៖ សាក /help «ម៉ោងប៉ុន្មាន?» ឬបិទភ្ជាប់តំណ។",
		"ឥឡូវម៉ោង ", "ថ្ងៃនេះគឺ ", "Token ថ្ងៃនេះ៖ %d នៃ %d (%.0f%%)។ រឿងញឹកញាប់ចំណាយ 0 ហើយសំណួរបើកមានថវិកាកំណត់។",
		"រកមិនឃើញក្នុងការចងចាំអំពី៖ ", "នេះជាអ្វីដែលខ្ញុំរកឃើញក្នុងការចងចាំ៖\n"},
	"ko": {"안녕하세요! 저는 Chase 🐶, 당신의 가벼운 에이전트입니다: 작고, 충실하고, 토큰을 아낍니다. 인사, 시간, 상태, 메모리 검색은 0 토큰입니다. /status나 /help를 해 보세요.",
		"저는 Chase 🐶입니다. 자주 묻는 것은 제가 직접 답합니다, 0 토큰:\n• /status — 실제 상태: 모델, 오늘 토큰, 메모리\n• «어떤 모델이야?» — 정체성과 설정된 모델\n• «지금 몇 시야?» / «오늘은 며칠이야?»\n• «…가 누구인지 검색해» — 출처 있는 웹, 명령어 불필요\n• 링크를 붙여 넣으세요 — 읽어 드립니다 (X/Facebook도, 0 토큰)\n• «내일 7시에 알려줘…» — 안전한 cron\n• «검색: <주제>» — cerebro 메모리만\n나머지는 관련 조각만과 고정 토큰 예산으로 모델에 보냅니다.",
		"천만에요! 🐶 물어보세요: 자주 묻는 것은 0 토큰입니다.", "또 봐요! 🐶 여기 있을게요, 토큰을 태우지 않고요.",
		"그 명령어는 아직 모릅니다: /%s 🐶. /help나 /status를 해 보세요, 둘 다 0 토큰입니다.",
		"저는 Chase 🐶입니다. 평범한 말로 물어보세요: /help, «지금 몇 시야?» 또는 링크를 붙여 넣으세요.",
		"지금은 ", "오늘은 ", "오늘 토큰: %d / %d (%.0f%%). 자주 묻는 것은 0, 열린 질문은 고정 예산입니다.",
		"메모리에서 찾지 못했습니다: ", "메모리에서 찾은 것입니다:\n"},
	"hi": {"नमस्ते! मैं Chase 🐶 हूँ, आपका हल्का एजेंट: छोटा, वफ़ादार और टोकन बचाने वाला। अभिवादन, समय, स्थिति और स्मृति खोज 0 टोकन में। /status या /help आज़माएँ।",
		"मैं Chase 🐶 हूँ। आम बातें मैं खुद जवाब देता हूँ, 0 टोकन:\n• /status — असली स्थिति: मॉडल, आज के टोकन, स्मृति\n• «तुम कौन-सा मॉडल हो?» — पहचान और सेट मॉडल\n• «अभी समय क्या है?» / «आज कौन-सा दिन है?»\n• «खोजो कौन है…» — स्रोत सहित वेब, कोई कमांड नहीं सीखना\n• कोई लिंक चिपकाएँ — मैं पढ़ता हूँ (X/Facebook भी, 0 टोकन)\n• «कल 7 बजे याद दिलाना…» — सुरक्षित cron\n• «खोजो: <विषय>» — सिर्फ़ cerebro स्मृति\nबाकी सिर्फ़ संबंधित टुकड़ों और तय टोकन बजट के साथ मॉडल को जाता है।",
		"आपका स्वागत है! 🐶 पूछिए: आम बातें 0 टोकन में।", "फिर मिलेंगे! 🐶 मैं यहीं हूँ, ध्यान से और टोकन जलाए बिना।",
		"वह कमांड मैं अभी नहीं जानता: /%s 🐶। /help या /status आज़माएँ, दोनों 0 टोकन।",
		"मैं Chase 🐶 हूँ। सामान्य शब्दों में पूछिए: /help, «अभी समय क्या है?» या लिंक चिपकाएँ।",
		"अभी ", "आज ", "आज के टोकन: %d / %d (%.0f%%)। आम बातें 0, खुले सवाल तय बजट में।",
		"स्मृति में नहीं मिला: ", "स्मृति में यह मिला:\n"},
	"ar": {"مرحبًا! أنا Chase 🐶، وكيلك الخفيف: صغير ووفي وحريص على الرموز. اسأل ما تحتاجه — التحيات والوقت والحالة والبحث في الذاكرة تكلف 0 رمز. جرّب /status أو /help.",
		"أنا Chase 🐶. الأمور المتكررة أجيبها بنفسي، بـ0 رمز:\n• /status — الحالة الحقيقية: النموذج ورموز اليوم والذاكرة\n• «ما النموذج الذي أنت عليه؟» — الهوية والنموذج المضبوط\n• «كم الساعة؟» / «ما يوم اليوم؟»\n• «ابحث من هو…» — ويب موثّق، دون أوامر للحفظ\n• الصق أي رابط — أقرأه (X/Facebook أيضًا، 0 رمز)\n• «ذكّرني غدًا الساعة 7…» — cron آمن\n• «ابحث: <موضوع>» — ذاكرة cerebro فقط\nالباقي يذهب إلى النموذج مع المقاطع ذات الصلة فقط وميزانية رموز مغلقة.",
		"على الرحب! 🐶 اسأل: المتكرر يكلف 0 رمز.", "إلى اللقاء! 🐶 أبقى هنا، منتبهًا ودون حرق رموز.",
		"لا أعرف هذا الأمر بعد: /%s 🐶. جرّب /help أو /status، يكلفان 0 رمز.",
		"أنا Chase 🐶. اسأل بكلمات عادية: جرّب /help أو «كم الساعة؟» أو الصق رابطًا.",
		"الساعة ", "اليوم ", "رموز اليوم: %d من %d (%.0f%%). المتكرر يكلف 0 والمفتوح بميزانية مغلقة.",
		"لم أجد في الذاكرة شيئًا عن: ", "هذا ما وجدته في الذاكرة:\n"},
	"vi": {"Xin chào! Tôi là Chase 🐶, agent nhẹ của bạn: nhỏ, trung thành và tiết kiệm token. Hỏi gì cũng được — chào hỏi, giờ, trạng thái và tìm trong bộ nhớ tốn 0 token. Thử /status hoặc /help.",
		"Tôi là Chase 🐶. Việc thường gặp tôi tự trả lời, 0 token:\n• /status — trạng thái thật: mô hình, token hôm nay, bộ nhớ\n• «bạn là mô hình nào?» — danh tính và mô hình đã cấu hình\n• «mấy giờ rồi?» / «hôm nay là ngày nào?»\n• «tìm xem ai là…» — web có trích dẫn, không cần học lệnh\n• dán bất kỳ liên kết nào — tôi đọc (X/Facebook cũng được, 0 token)\n• «nhắc tôi mai lúc 7 giờ…» — cron an toàn\n• «tìm: <chủ đề>» — chỉ bộ nhớ cerebro\nPhần còn lại gửi tới mô hình chỉ với mảnh liên quan và ngân sách token cố định.",
		"Không có gì! 🐶 Cứ hỏi: việc thường gặp tốn 0 token.", "Hẹn gặp lại! 🐶 Tôi ở đây, chú ý và không đốt token.",
		"Lệnh đó tôi chưa biết: /%s 🐶. Thử /help hoặc /status, tốn 0 token.",
		"Tôi là Chase 🐶. Hỏi bằng lời bình thường: thử /help, «mấy giờ rồi?» hoặc dán liên kết.",
		"Bây giờ là ", "Hôm nay là ", "Token hôm nay: %d / %d (%.0f%%). Việc thường gặp tốn 0, câu hỏi mở có ngân sách cố định.",
		"Không tìm thấy trong bộ nhớ về: ", "Đây là thứ tôi tìm thấy trong bộ nhớ:\n"},
	"th": {"สวัสดี! ผมคือ Chase 🐶 เอเจนต์เบาของคุณ: ตัวเล็ก ซื่อสัตย์ และประหยัดโทเค็น ถามได้เลย — การทักทาย เวลา สถานะ และการค้นหน่วยความจำใช้ 0 โทเค็น ลอง /status หรือ /help",
		"ผมคือ Chase 🐶 เรื่องที่ถามบ่อยผมตอบเอง 0 โทเค็น:\n• /status — สถานะจริง: โมเดล โทเค็นวันนี้ หน่วยความจำ\n• «คุณเป็นโมเดลอะไร?» — ตัวตนและโมเดลที่ตั้งไว้\n• «กี่โมงแล้ว?» / «วันนี้วันอะไร?»\n• «ค้นหาว่าใครคือ…» — เว็บมีอ้างอิง ไม่ต้องเรียนคำสั่ง\n• วางลิงก์ใดก็ได้ — ผมอ่านให้ (X/Facebook ก็ได้ 0 โทเค็น)\n• «เตือนผมพรุ่งนี้ 7 โมง…» — cron ปลอดภัย\n• «ค้นหา: <หัวข้อ>» — หน่วยความจำ cerebro เท่านั้น\nที่เหลือส่งไปโมเดลพร้อมเฉพาะชิ้นที่เกี่ยวข้องและงบโทเค็นคงที่",
		"ยินดีครับ! 🐶 ถามเลย: เรื่องบ่อยใช้ 0 โทเค็น", "แล้วเจอกัน! 🐶 ผมอยู่ตรงนี้ ไม่เผาโทเค็น",
		"คำสั่งนั้นผมยังไม่รู้จัก: /%s 🐶 ลอง /help หรือ /status ใช้ 0 โทเค็น",
		"ผมคือ Chase 🐶 ถามด้วยคำธรรมดา: ลอง /help «กี่โมงแล้ว?» หรือวางลิงก์",
		"ตอนนี้ ", "วันนี้คือ ", "โทเค็นวันนี้: %d / %d (%.0f%%) เรื่องบ่อยใช้ 0 คำถามเปิดมีงบคงที่",
		"ไม่พบในหน่วยความจำเกี่ยวกับ: ", "นี่คือสิ่งที่พบในหน่วยความจำ:\n"},
	"id": {"Halo! Saya Chase 🐶, agen ringan Anda: kecil, setia, dan hemat token. Tanya apa saja — sapaan, jam, status, dan pencarian memori 0 token. Coba /status atau /help.",
		"Saya Chase 🐶. Yang sering ditanya saya jawab sendiri, 0 token:\n• /status — status nyata: model, token hari ini, memori\n• «kamu model apa?» — identitas dan model terkonfigurasi\n• «jam berapa sekarang?» / «hari ini tanggal berapa?»\n• «cari siapa…» — web bersitasi, tanpa perintah untuk dipelajari\n• tempel tautan apa pun — saya baca (X/Facebook juga, 0 token)\n• «ingatkan saya besok jam 7…» — cron aman\n• «cari: <topik>» — hanya memori cerebro\nSisanya ke model hanya dengan potongan relevan dan anggaran token tetap.",
		"Sama-sama! 🐶 Tanya saja: yang sering 0 token.", "Sampai jumpa! 🐶 Saya di sini, waspada dan tidak membakar token.",
		"Perintah itu belum saya kenal: /%s 🐶. Coba /help atau /status, 0 token.",
		"Saya Chase 🐶. Tanya dengan kata biasa: coba /help, «jam berapa sekarang?» atau tempel tautan.",
		"Sekarang jam ", "Hari ini ", "Token hari ini: %d dari %d (%.0f%%). Yang sering 0, pertanyaan terbuka anggaran tetap.",
		"Tidak ditemukan di memori tentang: ", "Ini yang saya temukan di memori:\n"},
	"tr": {"Merhaba! Ben Chase 🐶, hafif ajanın: küçük, sadık ve token konusunda dikkatli. Sor istediğini — selamlaşma, saat, durum ve bellek araması 0 token. /status veya /help dene.",
		"Ben Chase 🐶. Sık sorulanları kendim yanıtlarım, 0 token:\n• /status — gerçek durum: model, bugünkü tokenlar, bellek\n• «hangi modelsin?» — kimlik ve yapılandırılmış model\n• «saat kaç?» / «bugün hangi gün?»\n• «ara kimdir…» — kaynaklı web, öğrenilecek komut yok\n• bir bağlantı yapıştır — okurum (X/Facebook da, 0 token)\n• «yarın 7'de hatırlat…» — güvenli cron\n• «ara: <konu>» — yalnızca cerebro belleği\nGerisi yalnızca ilgili parçalar ve sabit token bütçesiyle modele gider.",
		"Rica ederim! 🐶 Sor: sık sorulanlar 0 token.", "Görüşürüz! 🐶 Buradayım, dikkatli ve token yakmadan.",
		"O komutu henüz bilmiyorum: /%s 🐶. /help veya /status dene, 0 token.",
		"Ben Chase 🐶. Normal kelimelerle sor: /help, «saat kaç?» dene veya bağlantı yapıştır.",
		"Saat ", "Bugün ", "Bugünkü tokenlar: %d / %d (%.0f%%). Sık sorulanlar 0, açık sorular sabit bütçeli.",
		"Bellekte bulunamadı: ", "Bellekte bulduklarım:\n"},
	"pl": {"Cześć! Jestem Chase 🐶, Twój lekki agent: mały, wierny i oszczędny w tokenach. Pytaj o co chcesz — powitania, godzina, status i szukanie w pamięci kosztują 0 tokenów. Spróbuj /status lub /help.",
		"Jestem Chase 🐶. Częste sprawy odpowiadam sam, za 0 tokenów:\n• /status — prawdziwy status: model, tokeny dziś, pamięć\n• «jakim jesteś modelem?» — tożsamość i skonfigurowany model\n• «która godzina?» / «jaki dziś dzień?»\n• «szukaj, kim jest…» — web ze źródłami, bez komend do nauki\n• wklej link — przeczytam (X/Facebook też, 0 tokenów)\n• «przypomnij mi jutro o 7…» — bezpieczny cron\n• «szukaj: <temat>» — tylko pamięć cerebro\nReszta idzie do modelu tylko z istotnymi fragmentami i zamkniętym budżetem tokenów.",
		"Proszę bardzo! 🐶 Pytaj: częste kosztuje 0 tokenów.", "Do zobaczenia! 🐶 Jestem tutaj, uważny i bez palenia tokenów.",
		"Tej komendy jeszcze nie znam: /%s 🐶. Spróbuj /help lub /status, kosztują 0 tokenów.",
		"Jestem Chase 🐶. Pytaj zwykłymi słowami: spróbuj /help, «która godzina?» albo wklej link.",
		"Jest ", "Dziś jest ", "Tokeny dziś: %d z %d (%.0f%%). Częste kosztuje 0, otwarte ma zamknięty budżet.",
		"Nic w pamięci o: ", "To znalazłem w pamięci:\n"},
	"uk": {"Привіт! Я Chase 🐶, твій легкий агент: маленький, вірний і бережливий до токенів. Питай, що треба, — привітання, час, статус і пошук у пам'яті коштують 0 токенів. Спробуй /status або /help.",
		"Я Chase 🐶. Часте я відповідаю сам, за 0 токенів:\n• /status — реальний статус: модель, токени сьогодні, пам'ять\n• «яка ти модель?» — особистість і налаштована модель\n• «котра година?» / «який сьогодні день?»\n• «знайди, хто такий…» — веб із джерелами, без команд\n• встав посилання — я прочитаю (X/Facebook теж, 0 токенів)\n• «нагадай завтра о 7…» — безпечний cron\n• «знайди: <тема>» — лише пам'ять cerebro\nРешта йде моделі лише з потрібними фрагментами і закритим бюджетом токенів.",
		"Будь ласка! 🐶 Питай: часте коштує 0 токенів.", "До зустрічі! 🐶 Я тут, уважний і не палю токени.",
		"Цю команду я ще не знаю: /%s 🐶. Спробуй /help або /status, вони коштують 0 токенів.",
		"Я Chase 🐶. Питай звичайними словами: спробуй /help, «котра година?» або встав посилання.",
		"Зараз ", "Сьогодні ", "Токенів сьогодні: %d з %d (%.0f%%). Часте коштує 0, відкрите йде із закритим бюджетом.",
		"У пам'яті нічого не знайшов про: ", "Ось що знайшов у пам'яті:\n"},
}

// mainText returns the localized main message for code/key, if any.
func mainText(code, key string) (string, bool) {
	m, ok := localizedMain[code]
	if !ok {
		return "", false
	}
	switch key {
	case "greeting":
		return m.greeting, true
	case "help":
		return m.help, true
	case "thanks":
		return m.thanks, true
	case "bye":
		return m.bye, true
	case "unknown":
		return m.unknown, true
	case "empty":
		return m.empty, true
	case "time":
		return m.timePrefix, true
	case "date":
		return m.datePrefix, true
	case "budget":
		return m.budget, true
	case "memoryNone":
		return m.memoryNone, true
	case "memoryHead":
		return m.memoryHead, true
	}
	return "", false
}

// pickMain chooses localized > English > Spanish for a main message.
func pickMain(code, key, esText, enText string) string {
	if s, ok := mainText(code, key); ok {
		return s
	}
	if code != "" && code != "es" {
		return enText
	}
	return esText
}
