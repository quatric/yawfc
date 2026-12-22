package acww

import "fmt"

// Translations of schedule for the European version, in the same order. These are our own translations
// of the English letters; ENG and USA use the English text.
type translation struct {
	greeting, nintendo, friend, cornimer string
	bodies                               []string // by index in schedule
}

var translations = map[string]translation{
	"GER": {"Hallo", "Von Nintendo", "Dein Freund Nintendo", "Der mysteriöse Eicherich", []string{
		"Kabumm! Jeden Samstag im\nAugust gibt es abends\nwieder ein Feuerwerk!",
		"Bald ist wieder Schule.\nEin neues Muster soll dir\nden Abschied versüßen.",
		"Das Käferturnier naht!\nVergiss die Flöhe, nur der\ndickste Käfer gewinnt!",
		"Die beste Zeit für einen\nAusflug. Besuch doch mal\neine andere Stadt!",
		"Die Star Fox Command-\nStatistiken sind online!\nSlippy gibt's aber nicht.",
		"Zeit zum Büffeln, aber\nvergiss nicht, dich auch\nmal abzureagieren.",
		"Bald ist Jubeltag! Wer\nnichts Nettes weiß, sagt\neben etwas Kreatives.",
		"Das Eichelfest naht! Bald\nzollen mir alle Getreuen\neichigen Tribut. Hehe!",
		"Heute ist Flohmarkt! Die\nChance, alten Plunder an\nAhnungslose loszuwerden!",
		"Nur noch ein Tag Eichel-\nfest! Los, mein Hunger\nauf Eicheln ist riesig!",
		"Sonntag ist es so weit.\nDas hier lenkt dich beim\nlangen Warten etwas ab!",
		"Eine Kleinigkeit, um den\nStart von Wii Sports\nzu feiern!",
		"Erwiesen: Mit Bommelmütze\nist dir 34 Prozent wärmer\nals mit anderen Hüten.",
		"Nichts sagt \"Frohes Fest\"\nwie ein großes Feuer im\nWohnzimmer. Viel Spaß!",
		"Frohes 2007! Schreib doch\nzum neuen Jahr Briefe an\ndeine Lieblingsnachbarn!",
		"Nichts ziert ein Haus so\nwie ein Goldpokal. Bald\nist Angelturnier!",
		"Bald ist Jubeltag! Mit\nHonig fängt man mehr als\nmit Essig. Sei also NETT!",
		"Die Clubhouse Games-Seite\nist online. Besuch uns,\nwir zahlen dir was!!",
		"Lichter vertreiben den\nWinterblues. Komm zum\nLichterfest!",
		"Rosen sind schön,\nSchokolade auch. Noch\nschöner ist ein Freund.",
		"Frohen Karneval! Partyhut\nauf und mach ordentlich\nLärm!",
		"Als Familienschatz statt\nals Plunder verkauft sich\nalles besser. Nur so.",
		"Die Uhren werden bald\nvorgestellt! Energie\nsparen ist helle!",
		"Fängst du beim Turnier\neinen Kobold, dann lass\nihn lieber wieder frei.",
		"Nur so: Es ist Frühling.\nWie wäre es mal mit\netwas Putzen?",
		"Blumen brauchen Wasser,\naber auch Ruhe. Also hör\nauf herumzuzappeln!",
		"Des einen Müll ist des\nanderen Schatz. Denk an\nden Flohmarkt!",
		"Mai ist der Monat der\nsauberen Luft. Pflanz\ndoch Bäume und Blumen!",
		"Es wird heiß, damit bleibst\ndu kühl. Und vergiss den\nHut nicht!",
		"Eis: Sommergenuss oder\nRisiko? Werde kein Opfer\ndes Hirnfrosts!",
		"Unser neuer Plan gegen\ndie Hitze: Hier, stell\ndich einfach daneben.",
	}},
	"FRA": {"Salut", "De Nintendo", "Ton ami Nintendo", "Glandu le Mystérieux", []string{
		"KABOUM ! N'oublie pas :\nen août, feu d'artifice\ntous les samedis soirs !",
		"Bientôt la rentrée. Voici\nun nouveau motif pour\nadoucir la peine.",
		"Le concours d'insectes\narrive ! Seul le plus\ngros gagnera !",
		"Le moment idéal pour un\nvoyage. Va voir un ami\ndans une autre ville !",
		"Les stats Star Fox Command\nsont en ligne ! Pas de\nSlippy, prends ça !",
		"Il faut réviser, mais\nn'oublie pas de te\ndéfouler un peu.",
		"C'est bientôt la Fête de\nla Joie ! À défaut d'être\ngentil, sois original.",
		"La Fête des Glands est\nproche ! Mes fidèles vont\nm'honorer. Hé hé !",
		"Brocante aujourd'hui !\nIdéal pour refiler tes\nvieilleries aux autres !",
		"Plus qu'un jour de Fête\ndes Glands ! Vite, ma\nfaim de glands est grande !",
		"C'est dimanche le grand\njour. Voilà de quoi\npatienter jusque-là !",
		"Un petit cadeau pour\nfêter la sortie de\nWii Sports !",
		"Prouvé : un bonnet à\npompon tient 34 % plus\nchaud qu'un autre.",
		"Rien ne dit Joyeuses Fêtes\ncomme un grand feu dans\nle salon. Bonnes fêtes !",
		"Bonne année 2007 ! Écris\ndonc à tes voisins\npréférés pour la fêter.",
		"Rien n'égaie une maison\ncomme un trophée doré.\nVive la pêche !",
		"La Fête de la Joie vient !\nLe miel attire plus que\nle vinaigre. Sois GENTIL !",
		"Le portail Clubhouse Games\nest ouvert. Passe nous\nvoir, on te paie !",
		"Les lumières chassent le\ncafard d'hiver. Viens\naux Nuits Illuminées !",
		"Les roses sont belles,\nle chocolat aussi. Mais\nrien ne vaut un ami.",
		"Joyeux Mardi gras ! Mets\nton chapeau de fête et\nfais du bruit !",
		"Dis \"trésor de famille\"\net non \"vieillerie\" : tu\nvendras mieux.",
		"On avance bientôt les\nhorloges ! Économiser\nl'énergie, quelle idée !",
		"Si tu attrapes un lutin\nau concours de pêche,\nrelâche-le donc.",
		"Sans vouloir insister, le\nprintemps est là. Un peu\nde ménage ?",
		"Les fleurs veulent de\nl'eau, mais aussi du\ncalme. Cesse de t'agiter !",
		"Les déchets des uns font\nle trésor des autres.\nVive la brocante !",
		"Mai est le mois de l'air\npur. Plante donc des\narbres et des fleurs !",
		"Il fait chaud : voilà de\nquoi te rafraîchir. Et\nprends un chapeau !",
		"La glace : délice d'été\nou danger ? Gare au\ncerveau gelé !",
		"Notre nouveau plan anti-\nchaleur : tiens, mets-toi\nà côté de ça.",
	}},
	"SPN": {"Hola", "De Nintendo", "Tu amigo Nintendo", "Don Bellota el Misterioso", []string{
		"¡PUM! ¡PAM! ¡En agosto\nhay fuegos artificiales\ntodos los sábados noche!",
		"Toca volver a estudiar.\nUn nuevo diseño para\naliviar la pena.",
		"¡Llega el torneo de\nbichos! ¡Solo ganará\nel más grande!",
		"Es el momento de viajar.\n¡Visita a un amigo en\notro pueblo!",
		"¡Ya hay estadísticas de\nStar Fox Command! No\nhay Slippy, toma esto.",
		"Toca estudiar duro, pero\nno olvides desahogarte\nde vez en cuando.",
		"¡Pronto es el Día Alegre!\nSi no puedes decir algo\nbonito, sé creativo.",
		"¡Llega la Fiesta de la\nBellota! Mis fieles me\nrendirán tributo. ¡Je!",
		"¡Hoy hay mercadillo!\n¡Ideal para colocar tus\ntrastos a los incautos!",
		"¡Queda un día de Fiesta\nde la Bellota! ¡Mi hambre\nde bellotas no cesa!",
		"El domingo es el día.\n¡Toma esto para entretener\nla larga espera!",
		"¡Un detallito para\ncelebrar la salida de\nWii Sports!",
		"Está probado: un gorro\ncon borla abriga un 34 %\nmás que otros.",
		"Nada dice Felices Fiestas\ncomo una gran hoguera en\nel salón. ¡Felicidades!",
		"¡Feliz 2007! Celébralo\nescribiendo a tus vecinos\nfavoritos.",
		"Nada alegra una casa como\nun trofeo dorado. ¡Llega\nel torneo de pesca!",
		"¡Llega el Día Alegre! Se\ncazan más moscas con miel\nque con hiel. ¡Sé AMABLE!",
		"La web de Clubhouse Games\nya está lista. ¡Ven, que\nte pagamos!",
		"Las luces curan la tristeza\ndel invierno. ¡Ven a las\nNoches Luminosas!",
		"Las rosas son bonitas,\nel chocolate también. Pero\nmejor es un buen amigo.",
		"¡Feliz Carnaval! ¡Ponte\nel gorro de fiesta y\nhaz ruido!",
		"Venderás más si lo llamas\ntesoro familiar y no\ntrasto viejo. Un consejo.",
		"¡Pronto cambia la hora!\nAhorrar energía es una\nidea brillante.",
		"Si pescas un duende en\nel torneo, mejor suéltalo.",
		"No es por nada, pero ya es\nprimavera. ¿Y si limpias\nun poco?",
		"Las flores necesitan agua\ny también calma. ¡Deja de\nhacer el loco!",
		"La basura de unos es el\ntesoro de otros. ¡No\nolvides el mercadillo!",
		"Mayo es el mes del aire\nlimpio. ¡Planta árboles\ny flores!",
		"Aprieta el calor: usa esto\npara refrescarte. ¡Y ponte\nsombrero!",
		"Helado: ¿delicia o riesgo?\n¡No seas otra víctima del\ncerebro congelado!",
		"Nuestro nuevo plan contra\nel calor: toma, ponte\njunto a esto.",
	}},
	"ITA": {"Ciao", "Da Nintendo", "Il tuo amico Nintendo", "Ghiandolfo il Misterioso", []string{
		"KABUM! Ricorda che ad\nagosto ci sono i fuochi\nogni sabato sera!",
		"Si torna sui libri. Ecco\nun nuovo motivo per\naddolcire la pillola.",
		"Arriva la gara di insetti!\nSolo il più grosso\nvincerà!",
		"È il momento giusto per\nun viaggio. Vai a trovare\nun amico altrove!",
		"Le statistiche di Star Fox\nCommand sono online! Niente\nSlippy, prendi questo.",
		"È ora di studiare, ma\nogni tanto ricordati di\nsfogarti un po'.",
		"Arriva il Giorno Allegro!\nSe non puoi dire cose\ncarine, sii creativo.",
		"La Festa delle Ghiande è\nvicina! I miei fedeli mi\nrenderanno omaggio. Eh eh!",
		"Oggi c'è il mercatino!\nPerfetto per rifilare\ncianfrusaglie a qualcuno!",
		"Ultimo giorno di Festa\ndelle Ghiande! La mia fame\ndi ghiande è immensa!",
		"Domenica è il gran giorno.\nEcco qualcosa per passare\nl'attesa!",
		"Un pensierino per\nfesteggiare l'uscita\ndi Wii Sports!",
		"È provato: col pompon hai\nil 34 per cento più caldo\nche con altri cappelli.",
		"Niente dice Buone Feste\ncome un bel falò in\nsalotto. Auguri!",
		"Buon 2007! Festeggia\nscrivendo ai tuoi vicini\npreferiti.",
		"Niente ravviva la casa\ncome un trofeo d'oro.\nArriva la gara di pesca!",
		"Arriva il Giorno Allegro!\nSi prende più col miele\nche con l'aceto. Sii BUONO!",
		"È aperto il portale di\nClubhouse Games. Vieni,\nti paghiamo noi!",
		"Le luci scacciano la noia\ndell'inverno. Vieni alle\nNotti Luminose!",
		"Belle le rose, buoni i\ncioccolatini. Ma un vero\namico è ancora meglio.",
		"Buon Carnevale! Mettiti il\ncappellino e fai un po'\ndi baccano!",
		"Chiamalo tesoro di famiglia\ne non ciarpame: venderai\ndi più. Così, per dire.",
		"Presto torna l'ora legale!\nRisparmiare energia è\nun'idea brillante!",
		"Se peschi un folletto alla\ngara, ti conviene\nlasciarlo andare.",
		"Senza offesa, ma ormai è\nprimavera. Che ne dici\ndi pulire un po'?",
		"Ai fiori serve acqua, ma\nanche pace. Smettila di\nagitarti!",
		"Il rifiuto di uno è il\ntesoro di un altro. C'è\nil mercatino!",
		"Maggio è il mese dell'aria\npulita. Pianta alberi e\nfiori!",
		"Fa caldo: usa questo per\nrinfrescarti. E non\nscordare il cappello!",
		"Gelato: delizia o rischio?\nAttento al mal di testa\nda freddo!",
		"Il nostro nuovo piano anti\ncaldo: ecco, mettiti qui\naccanto.",
	}},
}

type text struct{ greeting, body, closing string }

func translate(l Letter, lang string) (text, error) {
	if lang == "USA" || lang == "ENG" {
		return text{"Dear", l.Body, l.Closing}, nil
	}
	t, ok := translations[lang]
	if !ok {
		return text{}, fmt.Errorf("unknown language %q", lang)
	}
	closing := t.nintendo
	switch l.Closing {
	case "Your friend, Nintendo":
		closing = t.friend
	case "Cornimer the Mysterious":
		closing = t.cornimer
	}
	for i, s := range schedule {
		if s.Month == l.Month && s.Day == l.Day && i < len(t.bodies) {
			return text{t.greeting, t.bodies[i], closing}, nil
		}
	}
	return text{}, fmt.Errorf("no %s translation for the %d/%d letter", lang, l.Month, l.Day)
}
