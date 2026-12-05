package web

type homeCopy struct {
	heading, intro, start, guest string
	skip, languages, notice      string
}

func homeLanguages() [3]struct{ tag, label, name string } {
	return [3]struct{ tag, label, name string }{
		{"uk", "УКР", "Українська"},
		{"de", "DE", "Deutsch"},
		{"en", "EN", "English"},
	}
}

func homeText(lang string) homeCopy {
	switch lang {
	default:
		return homeCopy{
			heading:   "Бухгалтерський облік на практиці",
			intro:     "На практичних прикладах навчись розбирати господарські операції, робити проведення й перевіряти баланс.",
			start:     "Почати навчання",
			guest:     "Навчання без реєстрації",
			skip:      "До основного вмісту",
			languages: "Мова сторінки",
			notice:    "Матеріали призначені для навчання. За бухгалтерською чи податковою консультацією звертайся до фахівця.",
		}
	case "de":
		return homeCopy{
			heading:   "Buchhaltung praktisch lernen",
			intro:     "Analysiere Geschäftsvorfälle, erstelle Buchungssätze und prüfe die Bilanz anhand praktischer Beispiele.",
			start:     "Jetzt lernen",
			guest:     "Lernen ohne Registrierung",
			skip:      "Zum Hauptinhalt",
			languages: "Seitensprache",
			notice:    "Die Inhalte dienen dem Lernen. Wende dich für Buchhaltungs- oder Steuerberatung an eine Fachperson.",
		}
	case "en":
		return homeCopy{
			heading:   "Learn accounting by doing",
			intro:     "Use practical examples to analyse transactions, post journal entries and check the balance sheet.",
			start:     "Start learning",
			guest:     "Learn without signing up",
			skip:      "Skip to main content",
			languages: "Page language",
			notice:    "These materials are for learning. For accounting or tax advice, consult a qualified professional.",
		}
	}
}
