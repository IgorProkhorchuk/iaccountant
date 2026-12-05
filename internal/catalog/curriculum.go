package catalog

type CurriculumSection struct {
	Title    string
	Topics   []string
	TheoryID string
}

func Curriculum(locale string) []CurriculumSection {
	modules := curriculumModules()
	sections := make([]CurriculumSection, 0, len(modules))
	for _, module := range modules {
		topics := make([]string, 0, len(module.topics))
		for _, topic := range module.topics {
			topics = append(topics, topic.in(locale))
		}
		sections = append(sections, CurriculumSection{
			Title:    module.title.in(locale),
			Topics:   topics,
			TheoryID: module.theoryID,
		})
	}
	return sections
}

type curriculumText struct {
	uk, de, en string
}

func (t curriculumText) in(locale string) string {
	switch locale {
	case "de":
		return t.de
	case "en":
		return t.en
	default:
		return t.uk
	}
}

type curriculumModule struct {
	title    curriculumText
	theoryID string
	topics   []curriculumText
}

func curriculumModules() []curriculumModule {
	return []curriculumModule{
		{title: curriculumText{
			uk: "Для чого бізнесу облік і як його організувати",
			de: "Wozu Betriebe Buchführung brauchen und wie sie beginnen",
			en: "Why businesses keep accounts and how to get started",
		}, topics: []curriculumText{
			{
				uk: "Які рішення приймають за обліковими даними",
				de: "Welche Entscheidungen Buchführungsdaten unterstützen",
				en: "Decisions supported by accounting records",
			},
			{
				uk: "Коли виникає і припиняється обов’язок вести книги",
				de: "Wann die Pflicht zur Buchführung beginnt und endet",
				en: "When the duty to keep books begins and ends",
			},
			{
				uk: "Торгові та податкові підстави, винятки й обов’язкові записи",
				de: "Handels- und steuerrechtliche Grundlagen, Ausnahmen und Pflichtaufzeichnungen",
				en: "Commercial and tax grounds, exceptions and required records",
			},
			{
				uk: "Результат за надходженнями й виплатами та результат за балансовим обліком",
				de: "Ergebnis nach Ein- und Auszahlungen oder nach Bilanzierung",
				en: "Profit measured by cash receipts and payments or by balance-sheet accounting",
			},
		}},
		{title: curriculumText{
			uk: "Від господарської події до балансу",
			de: "Vom Geschäftsvorfall zum Bilanzbild",
			en: "From a business event to the balance sheet",
		}, theoryID: "a", topics: []curriculumText{
			{
				uk: "Як первинний документ підтверджує господарську подію",
				de: "Wie ein Beleg einen Geschäftsvorfall nachweist",
				en: "How a source document supports a business event",
			},
			{
				uk: "Що показують активи, власний капітал і зобов’язання",
				de: "Was Vermögen, Eigenkapital und Schulden zeigen",
				en: "What assets, equity and liabilities show",
			},
			{
				uk: "Як інвентаризаційний опис перетворюється на показники балансу",
				de: "Wie aus dem Bestandsverzeichnis Bilanzposten werden",
				en: "How the inventory record becomes balance-sheet figures",
			},
			{
				uk: "Фактичний підрахунок і перевірка залишків за записами",
				de: "Körperliche Bestandsaufnahme und Abgleich anhand von Aufzeichnungen",
				en: "Physical stocktaking and checking balances against records",
			},
			{
				uk: "Інвентаризація на дату, зі зміщенням дати, постійно та за вибіркою",
				de: "Stichtagsbezogene, zeitversetzte, permanente und stichprobenbasierte Inventur",
				en: "Stocktaking on a given date, at an adjusted date, continuously or by sampling",
			},
			{
				uk: "Як читати статті балансу та знаходити їхні рахунки",
				de: "Bilanzpositionen lesen und den zugehörigen Konten zuordnen",
				en: "Reading balance-sheet items and tracing them to their accounts",
			},
		}},
		{title: curriculumText{
			uk: "Як операції змінюють залишки",
			de: "Wie Geschäftsvorfälle Bestände verändern",
			en: "How transactions change account balances",
		}, topics: []curriculumText{
			{
				uk: "Перерозподіл між активами та зміни джерел фінансування",
				de: "Umschichtungen im Vermögen und Veränderungen der Finanzierung",
				en: "Transfers within assets and changes in financing",
			},
			{
				uk: "Одночасне збільшення і зменшення обох сторін балансу",
				de: "Wann beide Bilanzseiten wachsen oder schrumpfen",
				en: "When both sides of the balance sheet increase or decrease",
			},
			{
				uk: "Як із балансу відкрити активні та пасивні рахунки",
				de: "Aktiv- und Passivkonten aus der Bilanz eröffnen",
				en: "Opening asset and liability accounts from the balance sheet",
			},
			{
				uk: "Початковий залишок, обороти й сальдо на Т-рахунку",
				de: "Anfangsbestand, Bewegungen und Saldo im T-Konto",
				en: "Opening balance, activity and closing balance in a T-account",
			},
		}},
		{title: curriculumText{
			uk: "Дебет, кредит і проведення",
			de: "Vom Soll und Haben zum Buchungssatz",
			en: "From debits and credits to journal entries",
		}, theoryID: "b", topics: []curriculumText{
			{
				uk: "Дебет і кредит для збільшення та зменшення залишків",
				de: "Soll und Haben bei Zu- und Abgängen",
				en: "Debits and credits for increases and decreases in balances",
			},
			{
				uk: "Прості й складні проведення та рівність сторін",
				de: "Einfache und zusammengesetzte Buchungen mit gleichen Summen",
				en: "Simple and compound entries with equal totals",
			},
			{
				uk: "Розрахунки з покупцями й постачальниками за відкритими сумами",
				de: "Offene Posten von Kunden und Lieferanten verfolgen",
				en: "Tracking open items for customers and suppliers",
			},
			{
				uk: "Рух між касою та банком і кошти в дорозі",
				de: "Transfers zwischen Kasse und Bank und die Rolle des Geldtransits",
				en: "Transfers between cash and bank and the use of cash in transit",
			},
			{
				uk: "Як зіставити касові документи та банківські виписки",
				de: "Kassenbelege und Bankauszüge aufeinander abstimmen",
				en: "Matching cash records and bank statements",
			},
		}},
		{title: curriculumText{
			uk: "Регістри, план рахунків і контроль",
			de: "Bücher, Kontenplan und Nachvollziehbarkeit",
			en: "Books, the chart of accounts and accounting controls",
		}, topics: []curriculumText{
			{
				uk: "Хронологічний журнал, головна книга й допоміжні регістри",
				de: "Chronologisches Journal, Hauptbuch und Nebenbücher",
				en: "The chronological journal, general ledger and subsidiary ledgers",
			},
			{
				uk: "Типова структура рахунків і робочий план підприємства",
				de: "Kontenrahmen und betrieblicher Kontenplan",
				en: "The standard accounts framework and the business chart of accounts",
			},
			{
				uk: "Рахунки обліку засобів, результату, товарів, податків і контрагентів",
				de: "Konten für Bestände, Ergebnis, Waren, Steuern und Geschäftspartner",
				en: "Accounts for balances, income and expenses, goods, taxes and counterparties",
			},
			{
				uk: "Як простежити операцію від запису до документа й назад",
				de: "Buchungen zum Beleg und den Beleg zur Buchung zurückverfolgen",
				en: "Tracing an entry back to its document and vice versa",
			},
			{
				uk: "Якість записів, виправлення й наслідки порушень",
				de: "Qualität der Aufzeichnungen, Korrekturen und Folgen von Verstößen",
				en: "Quality of records, corrections and consequences of breaches",
			},
			{
				uk: "Зберігання паперових та електронних доказів і доступ до них",
				de: "Aufbewahrung und Zugriff bei Papier- und Digitalbelegen",
				en: "Retention and access for paper and electronic records",
			},
		}},
		{title: curriculumText{
			uk: "Від оборотів до фінансового результату",
			de: "Vom Kontenumsatz zum Periodenergebnis",
			en: "From account movements to the period result",
		}, theoryID: "c", topics: []curriculumText{
			{
				uk: "Як провести дохід або витрату та відрізнити їх від руху грошей",
				de: "Erträge und Aufwendungen verbuchen und von Zahlungen unterscheiden",
				en: "Recording income and expenses and distinguishing them from cash flows",
			},
			{
				uk: "Поточна витрата чи придбання активу",
				de: "Laufender Aufwand oder Zugang eines Vermögenswerts",
				en: "Current expense or acquisition of an asset",
			},
			{
				uk: "Закриття рахунків доходів і витрат та перенесення результату",
				de: "Ertrags- und Aufwandskonten abschließen und das Ergebnis übertragen",
				en: "Closing income and expense accounts and transferring the result",
			},
			{
				uk: "Робоча відомість оборотів і залишків для звірки рахунків",
				de: "Eine Summen- und Saldenübersicht zur Abstimmung der Konten nutzen",
				en: "Using a trial balance to reconcile the accounts",
			},
			{
				uk: "Цикл від початкових залишків через проведення до кінцевого балансу",
				de: "Vom Anfangsbestand über die Buchungen zur Schlussbilanz",
				en: "The cycle from opening balances through entries to the closing balance sheet",
			},
		}},
		{title: curriculumText{
			uk: "Купівля, продаж і валовий результат",
			de: "Waren einkaufen, verkaufen und den Rohertrag bestimmen",
			en: "Buying and selling goods and measuring gross profit",
		}, topics: []curriculumText{
			{
				uk: "Облік надходження, вибуття та залишку товарів",
				de: "Wareneingänge, Abgänge und Bestände erfassen",
				en: "Recording goods received, goods sold and inventory on hand",
			},
			{
				uk: "Транспортні й інші супутні витрати при купівлі та збуті",
				de: "Fracht und andere Nebenkosten von Beschaffung und Vertrieb",
				en: "Freight and other incidental costs in purchasing and distribution",
			},
			{
				uk: "Як закрити товарні рахунки та визначити собівартість реалізації",
				de: "Warenkonten abschließen und den Wareneinsatz ermitteln",
				en: "Closing merchandise accounts and determining the cost of goods sold",
			},
			{
				uk: "Зв’язок чистого доходу від продажу, собівартості й валового прибутку",
				de: "Zusammenhang zwischen Nettoerlös, Wareneinsatz und Rohertrag",
				en: "How net sales, cost of goods sold and gross profit fit together",
			},
		}},
		{title: curriculumText{
			uk: "ПДВ у внутрішніх операціях",
			de: "Umsatzsteuer bei Inlandsgeschäften",
			en: "VAT on domestic transactions",
		}, topics: []curriculumText{
			{
				uk: "Оподатковувані операції, звільнення та місце постачання",
				de: "Steuerpflichtige und befreite Umsätze sowie der Leistungsort",
				en: "Taxable and exempt transactions and the place of supply",
			},
			{
				uk: "Що утворює базу, як застосовують ставку та коли виникає податок",
				de: "Bemessungsgrundlage, Steuersatz und Entstehungszeitpunkt einordnen",
				en: "Identifying the tax base, applying the rate and determining when tax arises",
			},
			{
				uk: "Режими для малих підприємств і розрахунок за операцією або оплатою",
				de: "Regelungen für kleine Unternehmen und Besteuerung nach Leistung oder Zahlung",
				en: "Small-business regimes and accounting by supply date or payment",
			},
			{
				uk: "Облік ПДВ із продажів, вхідного ПДВ та суми до сплати",
				de: "Umsatzsteuer aus Verkäufen, Vorsteuer und Zahllast buchen",
				en: "Recording output VAT, input VAT and the amount payable",
			},
			{
				uk: "Звітність з ПДВ, строки подання, їх продовження та звірка з обліком",
				de: "Umsatzsteuermeldungen, Fristen, Fristverlängerungen und Abstimmung mit der Buchführung",
				en: "VAT reporting, filing deadlines, extensions and reconciliation to the books",
			},
		}},
		{title: curriculumText{
			uk: "Рахунки, знижки та аванси",
			de: "Rechnungen, Preisnachlässe und Anzahlungen",
			en: "Invoices, price adjustments and advances",
		}, topics: []curriculumText{
			{
				uk: "Звичайні й спрощені рахунки, транспортні квитки та електронний формат",
				de: "Reguläre und vereinfachte Rechnungen, Fahrausweise und das elektronische Format",
				en: "Standard and simplified invoices, transport tickets and electronic formats",
			},
			{
				uk: "Перевірка рахунків, зберігання та виправлення помилок у ПДВ",
				de: "Rechnungen prüfen, aufbewahren und Umsatzsteuerfehler korrigieren",
				en: "Checking and retaining invoices and correcting VAT errors",
			},
			{
				uk: "Коли вхідний ПДВ враховують і як коригують відрахування",
				de: "Wann Vorsteuer abziehbar ist und wie der Abzug berichtigt wird",
				en: "When input VAT can be deducted and how deductions are adjusted",
			},
			{
				uk: "Знижки, повернення й зміни ціни в обліку та ПДВ",
				de: "Rabatte, Rückgaben und Preisänderungen in Buchung und Steuer",
				en: "Accounting and VAT for discounts, returns and changes in price",
			},
			{
				uk: "Отримані й видані аванси за товари та майно, їх проведення й ПДВ",
				de: "Erhaltene und geleistete Anzahlungen für Waren und Anlagegüter, ihre Buchung und Umsatzsteuer",
				en: "Advances received and paid for goods and assets, including entries and VAT",
			},
		}},
		{title: curriculumText{
			uk: "ПДВ у транскордонній торгівлі",
			de: "Umsatzsteuer im grenzüberschreitenden Handel",
			en: "VAT in cross-border trade",
		}, topics: []curriculumText{
			{
				uk: "Територія оподаткування товарів і послуг",
				de: "Umsatzsteuerliche Gebiete für Waren und Dienstleistungen",
				en: "VAT territories for goods and services",
			},
			{
				uk: "Постачання, придбання й звітність між країнами ЄС",
				de: "Lieferungen, Erwerbe und Meldungen innerhalb der EU",
				en: "Supplies, acquisitions and reporting within the EU",
			},
			{
				uk: "Докази постачання й перевірка податкових ідентифікаторів",
				de: "Liefernachweise und Prüfung von Steueridentifikationsnummern",
				en: "Evidence of supply and checks on tax identifiers",
			},
			{
				uk: "Імпорт, експорт і відображення податку за митними документами",
				de: "Einfuhr, Ausfuhr und Steuerbuchungen anhand von Zollbelegen",
				en: "Imports, exports and VAT recorded using customs documents",
			},
			{
				uk: "Перенесення обов’язку сплати податку на отримувача",
				de: "Übergang der Steuerschuld auf den Leistungsempfänger",
				en: "Applying the reverse charge to the recipient of a supply",
			},
			{
				uk: "Онлайн-продажі, послуги за кордон і звірка декларацій",
				de: "Online-Verkäufe, grenzüberschreitende Leistungen und Abgleich der Meldungen",
				en: "Online sales, cross-border services and reconciling returns",
			},
		}},
		{title: curriculumText{
			uk: "Операції власників і особисте використання",
			de: "Geschäftsvorfälle mit Inhabern und private Nutzung",
			en: "Owner transactions and private use",
		}, topics: []curriculumText{
			{
				uk: "Як внески та вилучення змінюють капітал",
				de: "Wie Einlagen und Entnahmen das Eigenkapital verändern",
				en: "How contributions and drawings change equity",
			},
			{
				uk: "Вилучення товарів, послуг і майна з господарського використання",
				de: "Waren, Leistungen und Vermögensgegenstände für private Zwecke entnehmen",
				en: "Withdrawing goods, services and assets for private use",
			},
			{
				uk: "Навчальна оцінка безоплатної передачі й податкові наслідки",
				de: "Unentgeltliche Abgaben bewerten und Steuerfolgen einordnen",
				en: "Valuing supplies made free of charge and identifying tax implications",
			},
			{
				uk: "Особисте користування автомобілем і поїздки між домом та роботою",
				de: "Private Fahrzeugnutzung und Fahrten zwischen Wohnung und Arbeitsort",
				en: "Private vehicle use and travel between home and work",
			},
			{
				uk: "Як внески та вилучення враховують при порівнянні капіталу",
				de: "Einlagen und Entnahmen beim Kapitalvergleich berücksichtigen",
				en: "Accounting for contributions and drawings when comparing equity",
			},
		}},
		{title: curriculumText{
			uk: "Витрати з особливим порядком обліку",
			de: "Aufwendungen mit besonderer Behandlung",
			en: "Expenses with special accounting treatment",
		}, topics: []curriculumText{
			{
				uk: "Подарунки партнерам і працівникам та підтвердження витрат",
				de: "Geschenke an Geschäftspartner und Beschäftigte und ihre Nachweise",
				en: "Gifts to business partners and employees and their supporting records",
			},
			{
				uk: "Пожертви, представницькі заходи та корпоративні події",
				de: "Spenden, Bewirtung und betriebliche Veranstaltungen",
				en: "Donations, business entertainment and company events",
			},
			{
				uk: "Відрядження, проїзд, проживання та добові",
				de: "Dienstreisen, Fahrtkosten, Übernachtungen und Pauschalen",
				en: "Business trips, travel fares, accommodation and subsistence allowances",
			},
			{
				uk: "Витрати підприємства, особисті видатки, приватні податки та штрафи",
				de: "Betriebliche Kosten, private Ausgaben, persönliche Steuern und Bußgelder",
				en: "Business costs, personal expenses, personal taxes and fines",
			},
			{
				uk: "Як відокремити бухгалтерське визнання від податкового відрахування",
				de: "Buchhalterische Erfassung vom steuerlichen Abzug unterscheiden",
				en: "Distinguishing accounting recognition from tax deductibility",
			},
		}},
		{title: curriculumText{
			uk: "Зарплата й витрати роботодавця",
			de: "Entgeltabrechnung und Arbeitgeberkosten",
			en: "Payroll and employer costs",
		}, topics: []curriculumText{
			{
				uk: "Від нарахованої зарплати до чистої виплати",
				de: "Vom Bruttoentgelt zum Auszahlungsbetrag",
				en: "From gross pay to take-home pay",
			},
			{
				uk: "Утримані податки, внески працівника та зобов’язання за ними",
				de: "Steuerabzüge, Arbeitnehmerbeiträge und die zugehörigen Verbindlichkeiten",
				en: "Tax withholding, employee contributions and the resulting liabilities",
			},
			{
				uk: "Внески роботодавця, страхові й цільові збори",
				de: "Arbeitgeberbeiträge, Versicherungsbeiträge und Umlagen",
				en: "Employer contributions, insurance charges and levies",
			},
			{
				uk: "Натуральні виплати, пільги й компенсація витрат працівників",
				de: "Sachbezüge, Zusatzleistungen und Auslagenerstattungen",
				en: "Benefits in kind, other benefits and expense reimbursements",
			},
			{
				uk: "Аванси зарплати, позики працівникам і проміжні виплати",
				de: "Gehaltsvorschüsse, Arbeitgeberdarlehen und Abschlagszahlungen",
				en: "Pay advances, employee loans and interim payments",
			},
			{
				uk: "Проведення зарплати, виплати та переказ утриманих сум",
				de: "Entgelt buchen, auszahlen und einbehaltene Beträge abführen",
				en: "Posting payroll, paying staff and remitting withheld amounts",
			},
		}},
		{title: curriculumText{
			uk: "Податки в обліку підприємства",
			de: "Betriebliche Steuern in der Buchführung einordnen",
			en: "Classifying business taxes in the accounts",
		}, topics: []curriculumText{
			{
				uk: "Податки з обороту, доходу, прибутку та діяльності підприємства",
				de: "Steuern auf Umsätze, Einkommen, Gewinn und betriebliche Tätigkeit",
				en: "Taxes on turnover, income, profits and business activity",
			},
			{
				uk: "Податки на майно, транспорт та операції з нерухомістю",
				de: "Steuern auf Grundbesitz, Fahrzeuge und Grundstücksgeschäfte",
				en: "Taxes on property, vehicles and real estate transactions",
			},
			{
				uk: "Податки, які підприємство сплачує або утримує для інших осіб",
				de: "Steuern, die das Unternehmen selbst zahlt oder für andere einbehält",
				en: "Taxes the business pays itself or withholds on behalf of others",
			},
			{
				uk: "Нарахування, авансові платежі, розрахунки й додаткові нарахування",
				de: "Festsetzung, Vorauszahlungen, Abrechnungen und steuerliche Nebenbeträge",
				en: "Assessments, advance payments, settlements and related tax charges",
			},
			{
				uk: "Компетентний орган і звірка розрахунків за податками",
				de: "Zuständige Stelle und Abstimmung der Steuerkonten",
				en: "The responsible authority and reconciling tax accounts",
			},
		}},
		{title: curriculumText{
			uk: "Облік у виробничому циклі",
			de: "Buchungen entlang des Produktionsprozesses",
			en: "Accounting through the production cycle",
		}, topics: []curriculumText{
			{
				uk: "Придбання матеріалів, комплектувальних, товарів і готових виробів",
				de: "Materialien, Bauteile, Handelswaren und Fertigerzeugnisse beschaffen",
				en: "Purchasing materials, components, merchandise and finished goods",
			},
			{
				uk: "Від відпуску матеріалів до виробничої собівартості",
				de: "Vom Materialverbrauch zu den Herstellungskosten",
				en: "From material consumption to production cost",
			},
			{
				uk: "Незавершене виробництво, готова продукція й завершені послуги",
				de: "Unfertige und fertige Erzeugnisse sowie erbrachte Leistungen",
				en: "Work in progress, finished output and completed services",
			},
			{
				uk: "Як зміни залишків виробництва потрапляють у результат періоду",
				de: "Wie Bestandsänderungen aus der Produktion das Periodenergebnis beeinflussen",
				en: "How changes in production inventory affect the period result",
			},
		}},
		{title: curriculumText{
			uk: "До якого періоду належить операція",
			de: "Geschäftsvorfälle der richtigen Periode zuordnen",
			en: "Assigning transactions to the correct period",
		}, topics: []curriculumText{
			{
				uk: "Розмежування діяльності підприємства та віднесення до потрібного періоду",
				de: "Betriebliche Sachverhalte abgrenzen und der richtigen Periode zuordnen",
				en: "Separating business activities and assigning transactions to the correct period",
			},
			{
				uk: "Передплачені витрати та доходи, отримані за майбутній період",
				de: "Vorausbezahlte Aufwendungen und im Voraus vereinnahmte Erträge",
				en: "Prepaid expenses and income received in advance",
			},
			{
				uk: "Нараховані доходи й витрати без оплати на звітну дату",
				de: "Aufgelaufene Erträge und Aufwendungen ohne Zahlung am Stichtag",
				en: "Accrued income and expenses unpaid at the reporting date",
			},
			{
				uk: "Інші вимоги й борги, дисконт при фінансуванні та їх проведення",
				de: "Sonstige Forderungen und Schulden sowie Finanzierung mit Disagio buchen",
				en: "Posting other receivables and payables and financing discounts",
			},
			{
				uk: "Податок у перехідних операціях та закриття рахунків ПДВ",
				de: "Steuerbehandlung rund um den Stichtag und Abschluss der Umsatzsteuerkonten",
				en: "Tax treatment around the reporting date and closing VAT accounts",
			},
		}},
		{title: curriculumText{
			uk: "Як оцінити статтю перед включенням до балансу",
			de: "Bilanzposten vor dem Ausweis bewerten",
			en: "Measuring items before they enter the balance sheet",
		}, topics: []curriculumText{
			{
				uk: "Коли визнавати статтю та яке майно належить до діяльності",
				de: "Wann ein Posten anzusetzen ist und welche Güter betrieblich zuzuordnen sind",
				en: "When to recognise an item and which assets belong to the business",
			},
			{
				uk: "Первісна вартість придбання й витрати на виготовлення",
				de: "Anschaffungs- und Herstellungskosten herleiten",
				en: "Determining acquisition and production cost",
			},
			{
				uk: "Як обачність і зміна вартості впливають на оцінку",
				de: "Wie Vorsicht und Wertänderungen die Bewertung beeinflussen",
				en: "How prudence and value changes affect measurement",
			},
			{
				uk: "Торгова та податкова оцінка і їх зв’язок",
				de: "Handels- und Steuerbewertung und ihr Zusammenhang",
				en: "Commercial and tax measurement and how they relate",
			},
			{
				uk: "Як відображають ділову репутацію при придбанні бізнесу",
				de: "Geschäftswert beim Erwerb eines Unternehmens einordnen",
				en: "Accounting for goodwill acquired with a business",
			},
		}},
		{title: curriculumText{
			uk: "Необоротні активи від придбання до вибуття",
			de: "Anlagevermögen vom Zugang bis zum Abgang begleiten",
			en: "Non-current assets from acquisition to disposal",
		}, topics: []curriculumText{
			{
				uk: "Амортизоване та неамортизоване майно і його реєстр",
				de: "Abnutzbare und nicht abnutzbare Güter im Anlagenverzeichnis",
				en: "Depreciable and non-depreciable assets and their register",
			},
			{
				uk: "Строк використання й методи амортизації за часом або обсягом роботи",
				de: "Nutzungsdauer und zeit- oder leistungsbezogene Abschreibungsmethoden",
				en: "Useful life and time- or usage-based depreciation methods",
			},
			{
				uk: "Лінійна й прискорена амортизація, будівлі та малоцінні активи",
				de: "Lineare und beschleunigte Abschreibung, Gebäude und geringwertige Güter",
				en: "Straight-line and accelerated depreciation, buildings and low-value assets",
			},
			{
				uk: "Зменшення корисності, відновлення вартості та спрощені оцінки",
				de: "Wertminderung, Wertaufholung und vereinfachte Bewertung",
				en: "Impairment, reversals and simplified measurement",
			},
			{
				uk: "Ремонт, поліпшення, продаж та списання майна",
				de: "Reparaturen, Verbesserungen, Verkauf und Ausbuchung von Anlagen",
				en: "Repairs, improvements, sales and derecognition of assets",
			},
			{
				uk: "Інвестиційні пільги, спеціальна амортизація та особливості обліку електромобілів і гібридів",
				de: "Investitionsvergünstigungen, Sonderabschreibung und Besonderheiten bei Elektro- und Hybridfahrzeugen",
				en: "Investment incentives, special depreciation and treatment of electric and hybrid vehicles",
			},
		}},
		{title: curriculumText{
			uk: "Запаси, дебіторка та інші оборотні активи",
			de: "Vorräte, Forderungen und weitere kurzfristige Vermögenswerte",
			en: "Inventory, receivables and other current assets",
		}, topics: []curriculumText{
			{
				uk: "Як групувати оборотні активи в балансі",
				de: "Kurzfristige Vermögenswerte in der Bilanz gliedern",
				en: "Classifying current assets on the balance sheet",
			},
			{
				uk: "Оцінка запасів за інвентаризацією, собівартістю та ринковими даними",
				de: "Vorräte anhand von Inventur, Kosten und Marktwerten bewerten",
				en: "Measuring inventory using stocktaking, cost and market data",
			},
			{
				uk: "Платоспроможна, сумнівна та безнадійна дебіторка",
				de: "Einbringliche, zweifelhafte und uneinbringliche Forderungen",
				en: "Collectible, doubtful and uncollectible receivables",
			},
			{
				uk: "Індивідуальні й групові коригування вартості боргів покупців",
				de: "Einzelne und pauschale Wertkorrekturen bei Kundenforderungen",
				en: "Individual and collective adjustments to customer receivables",
			},
			{
				uk: "Оцінка коштів, залишків в іноземній валюті й короткострокових вкладень",
				de: "Zahlungsmittel, Fremdwährungsbestände und kurzfristige Wertpapiere bewerten",
				en: "Measuring cash, foreign currency balances and short-term investments",
			},
		}},
		{title: curriculumText{
			uk: "Капітал, борги та майбутні зобов’язання",
			de: "Eigenkapital, Schulden und ungewisse Verpflichtungen",
			en: "Equity, debt and uncertain obligations",
		}, topics: []curriculumText{
			{
				uk: "Як показують капітал у різних організаційних формах",
				de: "Eigenkapital in unterschiedlichen Rechtsformen ausweisen",
				en: "Presenting equity under different legal forms",
			},
			{
				uk: "Класифікація боргів за походженням і строком погашення",
				de: "Schulden nach Entstehung und Fälligkeit gliedern",
				en: "Classifying debt by origin and maturity",
			},
			{
				uk: "Оцінка зобов’язань, строк погашення та вплив валюти",
				de: "Schulden bewerten und Laufzeit und Währung berücksichtigen",
				en: "Measuring liabilities and accounting for maturity and currency",
			},
			{
				uk: "Коли створюють забезпечення, як їх оцінюють і переглядають",
				de: "Rückstellungen bilden, bewerten und überprüfen",
				en: "Recognising, measuring and reassessing provisions",
			},
			{
				uk: "Як використання забезпечення відрізняється від його сторнування",
				de: "Inanspruchnahme und Auflösung von Rückstellungen unterscheiden",
				en: "Distinguishing use from reversal of a provision",
			},
		}},
		{title: curriculumText{
			uk: "Від документів періоду до річної звітності",
			de: "Von den Belegen des Jahres zum Abschluss",
			en: "From the period’s documents to annual reporting",
		}, topics: []curriculumText{
			{
				uk: "Заключні проведення, інвентаризаційні розбіжності та виправлення",
				de: "Abschlussbuchungen, Inventurdifferenzen und Korrekturen",
				en: "Closing entries, stocktaking differences and corrections",
			},
			{
				uk: "Баланс, звіт про результат і перевірка зв’язку між ними",
				de: "Bilanz, Ergebnisrechnung und Abstimmung zwischen beiden",
				en: "The balance sheet, income statement and reconciliation between them",
			},
			{
				uk: "Відмінності бухгалтерських і податкових показників та позабалансові коригування",
				de: "Unterschiede zwischen Rechnungslegung und Steuerrechnung sowie außerbilanzielle Korrekturen",
				en: "Differences between financial and tax figures and adjustments outside the balance sheet",
			},
			{
				uk: "Форми звітності й цифрове подання балансу та декларацій",
				de: "Berichtsformen und digitale Übermittlung von Bilanz und Steuererklärungen",
				en: "Reporting formats and digital submission of the balance sheet and tax returns",
			},
			{
				uk: "Підсумковий кейс від пакета документів і проведень до звіреної звітності",
				de: "Abschlussfall vom Belegpaket und den Buchungen bis zum abgestimmten Bericht",
				en: "A capstone case from a set of documents and entries to reconciled reports",
			},
		}},
	}
}
