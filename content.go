package main

import (
	"html/template"
	"strings"
)

// words is a sentence in both languages. {home} stands for the front page of the language.
type words struct{ TR, EN string }

// Say is T for words that come from here and not from a template.
func (p page) Say(w words) template.HTML {
	return template.HTML(strings.ReplaceAll(string(p.T(w.TR, w.EN)), "{home}", p.Home))
}

// A look is one of the ready designs of Hale. The page can wear it: its colours are in assets/looks.css,
// its picture, a real one, in assets/looks/.
type look struct {
	ID        string
	Name, Ask words
}

func (page) Looks() []look { return looks }

var looks = []look{
	{"cam", words{"Cam", "Glass"}, words{"Deniz gibi olsun, camlar saydam dursun", "Make it feel like the sea, with glass windows"}},
	{"gunbatimi", words{"Gün batımı", "Sunset"}, words{"Gün batımı renkleri istiyorum", "I want the colours of a sunset"}},
	{"plak", words{"Plak", "Record"}, words{"Eski bir plak kapağına benzesin", "Make it look like an old record sleeve"}},
	{"nane", words{"Nane", "Mint"}, words{"Açık ve ferah olsun, nane yeşili", "Light and fresh, in mint green"}},
	{"lavanta", words{"Lavanta", "Lavender"}, words{"Lavanta tonları, çizgi yukarıda dursun", "Shades of lavender, with the bar at the top"}},
	{"kutup", words{"Kutup", "Arctic"}, words{"Buz gibi, soğuk ve sade", "Cold and plain, like ice"}},
	{"kagit", words{"Kağıt", "Paper"}, words{"Kâğıt gibi olsun, renk istemem", "Like paper, no colours please"}},
	{"fosfor", words{"Fosfor", "Phosphor"}, words{"Eski yeşil ekranlar gibi yap", "Make it like the old green screens"}},
}

// A moment is one everyday sentence and what Memo does with it. The names of the steps are
// those of the system, see internal/words in the repository "core".
type moment struct {
	ID                      string
	Ask, Step, Answer, Note words
	Asks                    bool // Memo stops here and waits for the person
}

func (page) Moments() []moment { return moments }

var moments = []moment{
	{
		ID:     "sound",
		Ask:    words{"Sesim gelmiyor, bakar mısın?", "I have no sound, can you look?"},
		Step:   words{"Sesi yönlendirdi", "Switched the sound"},
		Answer: words{"Ses monitöre gidiyordu. Hoparlöre aldım, şimdi duyman lazım.", "The sound was going to the monitor. I moved it to the speakers, you should hear it now."},
		Note:   words{"Hangi ayarın bozulduğunu bilmen gerekmez. Derdini yazarsın, nedenini Memo arar.", "You don’t have to know which setting is wrong. You describe the problem, Memo looks for the cause."},
	},
	{
		ID:     "size",
		Ask:    words{"Yazılar çok küçük", "The text is too small"},
		Step:   words{"Ekranı ayarladı", "Adjusted the display"},
		Answer: words{"Her şeyi biraz büyüttüm. Yetmezse söyle, daha da büyütürüm.", "I made everything a bit bigger. If that isn’t enough, tell me and I’ll go further."},
		Note:   words{"Ayarlar menüsünde dolaşmak yok. Yine de ayarları kendin açıp değiştirmek istersen hepsi yerinde.", "No wandering through menus. If you’d rather change a setting yourself, they are all there too."},
	},
	{
		ID:     "dark",
		Ask:    words{"Ekranı koyulaştır", "Make it dark"},
		Step:   words{"Görünümü değiştirdi", "Changed the look"},
		Answer: words{"Koyu görünüme geçtim.", "Switched to the dark look."},
		Note:   words{"Hiç dokunmazsan Hale gündüz açık, gece koyu durur.", "If you leave it alone, Hale is light by day and dark by night."},
	},
	{
		ID:     "printer",
		Ask:    words{"Yazıcı takıldı, yeniden başlat", "The printer is stuck, restart it"},
		Step:   words{"Yazdırmayı yeniden başlatıyor", "Restarting printing"},
		Answer: words{"Bekleyen yazdırma işleri birkaç saniye durur.", "Waiting print jobs pause for a few seconds."},
		Note:   words{"Bu iş bilgisayarın geneline dokunuyor. Memo burada durur ve senden onay bekler.", "This one touches the whole computer, so Memo stops here and waits for your approval."},
		Asks:   true,
	},
	{
		ID:     "reminder",
		Ask:    words{"Yarın 9’da dişçiyi hatırlat", "Remind me of the dentist at 9 tomorrow"},
		Answer: words{"Tamam. Yarın 09.00’da haber veririm.", "Done. I’ll let you know tomorrow at 9:00."},
		Note:   words{"Memo ayarlardan ibaret değil: hatırlatır, internette arar, dosyalarını düzenler, sorularını yanıtlar.", "Memo does more than settings: it reminds you, searches the web, edits your files and answers questions."},
	},
}

type question struct{ Ask, Answer words }

func (page) Questions() []question { return questions }

var questions = []question{
	{
		words{"Ücretsiz mi?", "Is it free?"},
		words{"Evet, Hale için para ödemezsin. Memo’yu da ücretsiz kullanabilirsin. İstersen ona kendi yapay zekâ hesabını bağlarsın; o zaman yalnızca o hizmetin ücretini ödersin.",
			"Yes, you don’t pay for Hale. Memo can be used for free as well. If you prefer, you connect an AI account of your own, and then you pay only what that service charges."},
	},
	{
		words{"Beta ne demek?", "What does beta mean?"},
		words{"Hale gelişmeye devam ediyor: pürüzlerle karşılaşabilirsin, düzeltmeler güncellemeyle kendiliğinden gelir. Bir kez kurman yeter, yeni sürüm için yeniden kurmazsın. Önemli dosyalarının bir yedeği yine de olsun.",
			"Hale is still growing: you may meet rough edges, and the corrections arrive as updates by themselves. You install it once, never again for a new version. Do keep a copy of your important files."},
	},
	{
		words{"Kurarken dosyalarım silinir mi?", "Will installing it delete my files?"},
		words{"Diskin tamamını Hale’ye verirsen evet, o diskteki her şey silinir. Diskte boş yer ayırırsan Hale oraya, Windows’un yanına kurulur ve ötekilere dokunmaz. Son sayfada onaylayana kadar diske hiçbir şey yazılmaz. Hangisini seçersen seç, önce dosyalarını yedekle.",
			"If you give Hale the whole disk, yes: everything on that disk is erased. If you set aside free space, Hale goes there, next to Windows, and leaves the rest alone. Nothing is written until you confirm on the last page. Whichever you choose, back up your files first."},
	},
	{
		words{"Kullandığım programlar çalışır mı?", "Will my programs run?"},
		words{"Chrome, Firefox, LibreOffice, VLC, GIMP, Telegram ve Steam gibi pek çoğu kurulabilir. Yalnızca Windows için yazılmış programlarda söz veremeyiz: Hale’de onlar için özel bir çözüm yok. İşin böyle bir programa bağlıysa Windows’u da tut.",
			"Many can be installed: Chrome, Firefox, LibreOffice, VLC, GIMP, Telegram, Steam. We can’t promise anything for programs made only for Windows, because Hale has no special solution for them. If your work depends on one, keep Windows as well."},
	},
	{
		words{"Siyah ekrana komut yazmam gerekir mi?", "Do I have to type commands into a black window?"},
		words{"Hayır. Günlük işlerin hepsi fareyle ya da düz bir cümleyle yapılır. Komut yazmayı sevenler için o pencere de var, ama hiç açmasan da olur.",
			"No. Everyday things are done with the mouse or with a plain sentence. The window for commands is there for those who like it, and you never have to open it."},
	},
	{
		words{"İnternetsiz çalışır mı?", "Does it work without internet?"},
		words{"Bilgisayarın çalışır; uygulamaların, dosyaların ve ayarların açılır. Memo’nun ise çoğu seçenekte internete ihtiyacı var. En az 8 GB belleğin varsa Memo’yu bilgisayarının içinde çalışacak şekilde kurabilirsin.",
			"The computer does: your apps, files and settings open as usual. Memo needs the internet with most of its choices. With 8 GB of memory or more, you can set Memo up to run on the computer itself."},
	},
	{
		words{"Memo’ya yazdıklarım nereye gider?", "Where does what I write to Memo go?"},
		words{"Buna kurulumda sen karar verirsin. Ücretsiz seçenekte yazdıkların internetteki yapay zekâ hizmetlerine gider; onlar bunları saklayabilir ve kullanabilir. Kendi hesabını bağlarsan yalnızca seçtiğin şirkete gider. Memo bilgisayarında çalışırsa hiçbir yapay zekâ şirketine gitmez. Sağlık ve para gibi konularda son ikisinden birini seç. <a href=\"{home}docs/memo/\">Ayrıntısı</a>",
			"You decide that during installation. With the free choice, it goes to AI services on the internet, and they may keep it and use it. With your own account, it goes only to the company you chose. If Memo runs on your computer, it goes to no AI company. For things like health and money, take one of the last two. <a href=\"{home}docs/memo/\">The details</a>"},
	},
	{
		words{"Memo bir şeyi bozarsa?", "What if Memo breaks something?"},
		words{"Yaptığı her iş <em>Akış</em>’ta yazılıdır, geri alınabilenlerin yanında <em>Geri al</em> durur. Sistemle ilgili riskli işleri zaten sormadan yapamaz. Yine de kendi dosyaların Memo’ya açıktır, bu yüzden önemli olanların bir yedeği her zaman olsun.",
			"Everything it does is listed under <em>Activity</em>, with <em>Undo</em> beside whatever can be taken back. Risky changes to the system it cannot make without asking. Your own files are open to it, though, so always keep a copy of the important ones."},
	},
	{
		words{"Memo’yu istemiyorum, olur mu?", "Can I do without Memo?"},
		words{"Olur. Kurulumda <em>Sonra karar ver</em>’i seçersin, Memo kapalı kalır ve hiçbir yere bir şey göndermez. Geri kalan her şey çalışır.",
			"Yes. Choose <em>Decide later</em> during installation: Memo stays off and sends nothing anywhere. Everything else works."},
	},
}
