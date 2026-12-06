package catalog

type CurriculumSection struct {
	ID            string
	Title         string
	Goal          string
	Level         int
	Topics        []string
	Prerequisites []string
	TheoryID      string
}

func Curriculum(country, locale string) []CurriculumSection {
	modules := curriculumModules()
	sections := make([]CurriculumSection, 0, len(modules))
	for _, module := range modules {
		topics := make([]string, 0, len(module.topics)+1)
		for _, topic := range module.topics {
			topics = append(topics, topic.in(locale))
		}
		localTopic, theoryID := module.deTopic, module.deTheory
		if country == "ua" {
			localTopic, theoryID = module.uaTopic, module.uaTheory
		}
		if localTopic != (curriculumText{}) {
			topics = append(topics, localTopic.in(locale))
		}
		sections = append(sections, CurriculumSection{
			ID:            module.id,
			Title:         module.title.in(locale),
			Goal:          module.goal.in(locale),
			Level:         module.level,
			Topics:        topics,
			Prerequisites: module.prerequisites,
			TheoryID:      theoryID,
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
	id                 string
	level              int
	title, goal        curriculumText
	topics             []curriculumText
	prerequisites      []string
	deTopic, uaTopic   curriculumText
	deTheory, uaTheory string
}

func curriculumModules() []curriculumModule {
	return []curriculumModule{
		{
			id: "why-accounting", level: 1,
			title: curriculumText{"Навіщо потрібен бухгалтерський облік", "Wozu braucht ein Unternehmen Buchführung?", "Why businesses need accounting"},
			goal:  curriculumText{"Зрозумієте, яку інформацію дає облік і кому вона потрібна.", "Du erfährst, welche Informationen die Buchführung liefert und wer sie braucht.", "You’ll learn what accounting tells us and who uses that information."},
			topics: []curriculumText{
				{"Підприємство, господарські операції та користувачі інформації", "Unternehmen, Geschäftsvorfälle und Nutzer von Buchführungsinformationen", "Businesses, transactions and users of accounting information"},
				{"Що облік показує про майно, борги та результат діяльності", "Was die Buchführung über Vermögen, Schulden und Erfolg zeigt", "What accounting shows about assets, debts and business performance"},
				{"Обов’язки підприємства та нормативна база", "Aufzeichnungspflichten und ihre rechtlichen Grundlagen", "Record-keeping duties and their legal basis"},
			},
			deTopic: curriculumText{uk: "Торговий кодекс (HGB) і відмінність бухгалтерського обліку від податкового", de: "Handelsgesetzbuch (HGB) und die Abgrenzung zum Steuerrecht"},
			uaTopic: curriculumText{"Закон про бухгалтерський облік, НП(С)БО та відмінність від податкового обліку", "Das ukrainische Rechnungslegungsgesetz, nationale Rechnungslegungsstandards (NP(S)BO) und die Abgrenzung zum Steuerrecht", "Ukraine’s accounting law, national accounting standards (NP(S)BO) and the distinction from tax accounting"},
		},
		{
			id: "assets-and-balance-sheet", level: 1,
			title: curriculumText{"Майно підприємства та баланс", "Vermögen und Bilanz", "Business assets and the balance sheet"},
			goal:  curriculumText{"Навчитеся пояснювати, що має підприємство та за рахунок чого це майно сформоване.", "Du kannst erklären, welches Vermögen ein Unternehmen hat und wie es finanziert ist.", "You’ll learn to explain what a business owns and how it finances those assets."},
			topics: []curriculumText{
				{"Активи: склад майна та його використання", "Aktiva: Zusammensetzung und Verwendung des Vermögens", "Assets: what a business owns and how it uses those resources"},
				{"Пасиви: власний капітал, зобов’язання та джерела фінансування", "Passiva: Eigenkapital und Schulden als Finanzierungsquellen", "Equity and liabilities as sources of financing"},
				{"Балансове рівняння й вплив внесків власника та позик", "Bilanzgleichung und die Wirkung von Einlagen und Darlehen", "The accounting equation and the effect of owner contributions and loans"},
			},
			prerequisites: []string{"why-accounting"},
		},
		{
			id: "inventory-count", level: 1,
			title: curriculumText{"Інвентаризація майна та зобов’язань", "Inventur von Vermögen und Schulden", "Verifying assets and liabilities"},
			goal:  curriculumText{"Пов’яжете фактичні залишки з обліковими даними та балансом.", "Du lernst, tatsächliche Bestände mit den Aufzeichnungen und der Bilanz abzugleichen.", "You’ll learn to reconcile actual balances with the records and the balance sheet."},
			topics: []curriculumText{
				{"Мета, підготовка та способи проведення інвентаризації", "Zweck, Vorbereitung und Verfahren der Inventur", "Purpose, preparation and methods of stocktaking"},
				{"Перевірка майна, дебіторської заборгованості та зобов’язань", "Überprüfung von Vermögenswerten, Forderungen und Schulden", "Verifying assets, receivables and liabilities"},
				{"Документування результатів і відображення розбіжностей", "Dokumentation der Ergebnisse und Buchung von Inventurdifferenzen", "Documenting results and recording discrepancies"},
			},
			prerequisites: []string{"assets-and-balance-sheet"},
			deTheory:      "a",
		},
		{
			id: "balance-sheet-to-accounts", level: 1,
			title: curriculumText{"Від балансу до рахунків", "Von der Bilanz zu den Konten", "From the balance sheet to the accounts"},
			goal:  curriculumText{"Навчитеся показувати зміни окремої статті балансу на Т-рахунку.", "Du lernst, Veränderungen eines Bilanzpostens auf einem T-Konto darzustellen.", "You’ll learn to show changes in a balance sheet item on a T-account."},
			topics: []curriculumText{
				{"Будова Т-рахунку: дебет ліворуч, кредит праворуч", "Aufbau des T-Kontos: Soll links, Haben rechts", "The T-account: debit on the left, credit on the right"},
				{"Активні й пасивні рахунки: початкове сальдо, збільшення та зменшення", "Aktiv- und Passivkonten: Anfangsbestand, Zugänge und Abgänge", "Asset accounts and equity or liability accounts: opening balances, increases and decreases"},
				{"Обороти, кінцеве сальдо й зв’язок рахунків із балансом", "Kontenumsätze, Schlusssalden und der Bezug zur Bilanz", "Account movements, closing balances and their link to the balance sheet"},
			},
			prerequisites: []string{"assets-and-balance-sheet"},
		},
		{
			id: "double-entry", level: 1,
			title: curriculumText{"Подвійний запис і проведення", "Doppelte Buchführung und Buchungssätze", "Double-entry accounting and journal entries"},
			goal:  curriculumText{"Навчитеся самостійно визначати рахунки, сторони та суми проведення.", "Du lernst, die Konten, Buchungsseiten und Beträge für einen Buchungssatz zu bestimmen.", "You’ll learn which accounts to debit and credit and for what amounts."},
			topics: []curriculumText{
				{"Чотири типи змін балансу", "Die vier Arten von Bilanzveränderungen", "The four types of balance sheet changes"},
				{"Прості та складні проведення: дебет і кредит", "Einfache und zusammengesetzte Buchungssätze im Soll und Haben", "Debits and credits in simple and compound journal entries"},
				{"Вибір рахунків і перевірка рівності сум за дебетом і кредитом", "Konten auswählen und Soll- und Habensummen abgleichen", "Choosing accounts and checking that debit and credit totals match"},
			},
			prerequisites: []string{"balance-sheet-to-accounts"},
			deTheory:      "b",
			uaTheory:      "b",
		},
		{
			id: "documents-and-records", level: 1,
			title: curriculumText{"Документи й організація обліку", "Belege und Organisation der Buchführung", "Documents and accounting records"},
			goal:  curriculumText{"Навчитеся знаходити рахунки та простежувати операцію від документа до запису.", "Du lernst, das passende Konto zu finden und einen Geschäftsvorfall vom Beleg bis zur Buchung nachzuvollziehen.", "You’ll learn to find the right account and trace a transaction from its source document to the accounting entry."},
			topics: []curriculumText{
				{"Первинні документи, облікові регістри та зберігання даних", "Belege, Buchungsregister und Aufbewahrung von Aufzeichnungen", "Source documents, accounting registers and record retention"},
				{"План рахунків і пошук за номером або назвою", "Kontenplan und Suche nach Kontonummer oder Kontobezeichnung", "Using the chart of accounts to look up an account by name or number"},
				{"Каса, банк, виписки та перекази коштів між рахунками", "Kasse, Kontoauszüge und Überträge zwischen Konten", "Cash records, bank statements and transfers between accounts"},
			},
			deTopic:       curriculumText{uk: "Типовий і робочий плани рахунків (Kontenrahmen і Kontenplan) та кошти в дорозі (Geldtransit)", de: "Kontenrahmen, betrieblicher Kontenplan und Geldtransit"},
			uaTopic:       curriculumText{"План рахунків України; касові документи та кошти в дорозі", "Der ukrainische Kontenplan, Kassenbelege und Geldtransit", "The Ukrainian chart of accounts, cash documents and cash in transit"},
			prerequisites: []string{"double-entry"},
			uaTheory:      "a",
		},
		{
			id: "income-expenses-and-profit", level: 1,
			title: curriculumText{"Доходи, витрати та фінансовий результат", "Erträge, Aufwendungen und Ergebnis", "Income, expenses and profit or loss"},
			goal:  curriculumText{"Побачите, як діяльність підприємства змінює результат і власний капітал.", "Du siehst, wie sich die Geschäftstätigkeit auf das Ergebnis und das Eigenkapital auswirkt.", "You’ll see how business activity affects profit or loss and equity."},
			topics: []curriculumText{
				{"Доходи й витрати та їх відмінність від руху грошей", "Erträge und Aufwendungen im Unterschied zu Ein- und Auszahlungen", "How income and expenses differ from cash receipts and payments"},
				{"Визнання операцій і рахунки фінансового результату", "Erfassung von Geschäftsvorfällen und Konten zur Ergebnisermittlung", "Recognising transactions and using profit and loss accounts"},
				{"Прибуток, збиток та їх зв’язок із власним капіталом", "Gewinn, Verlust und ihr Zusammenhang mit dem Eigenkapital", "Profit, loss and their effect on equity"},
			},
			prerequisites: []string{"double-entry"},
			deTheory:      "c",
		},
		{
			id: "basic-accounting-cycle", level: 1,
			title: curriculumText{"Повний базовий обліковий цикл", "Der vollständige Buchführungszyklus", "The complete basic accounting cycle"},
			goal:  curriculumText{"Об’єднаєте баланс, рахунки та проведення в один послідовний приклад.", "Du verbindest Bilanz, Konten und Buchungssätze in einem Beispiel von der Eröffnung bis zum Abschluss.", "You’ll connect the balance sheet, accounts and journal entries in one example from opening to closing."},
			topics: []curriculumText{
				{"Початковий баланс і відкриття рахунків", "Eröffnungsbilanz und Eröffnung der Konten", "Opening balance sheet and opening the accounts"},
				{"Відображення операцій, обороти та перевірка залишків", "Geschäftsvorfälle buchen sowie Kontenumsätze und Salden prüfen", "Recording transactions and checking account activity and balances"},
				{"Визначення результату, закриття рахунків і кінцевий баланс", "Ergebnisermittlung, Kontenabschluss und Schlussbilanz", "Determining profit or loss, closing the accounts and preparing the closing balance sheet"},
			},
			deTopic:       curriculumText{uk: "Звірка оборотів і залишків за відомістю (Summen- und Saldenliste)", de: "Abstimmung mithilfe der Summen- und Saldenliste"},
			uaTopic:       curriculumText{"Початкові сальдо, оборотно-сальдова відомість і закриття на фінансовий результат", "Anfangssalden, Summen- und Saldenliste und Abschluss über das Ergebniskonto", "Opening balances, the trial balance and closing to the financial result"},
			prerequisites: []string{"documents-and-records", "income-expenses-and-profit"},
			uaTheory:      "c",
		},
		{
			id: "purchases-and-sales", level: 2,
			title: curriculumText{"Закупівлі, продажі та рух товарів", "Wareneinkauf, Verkauf und Warenbewegungen", "Purchases, sales and inventory movements"},
			goal:  curriculumText{"Навчитеся простежувати рух товару й формування результату від продажу.", "Du verfolgst den Warenfluss und ermittelst das Ergebnis aus dem Verkauf.", "You’ll learn to track goods and work out the profit on their sale."},
			topics: []curriculumText{
				{"Надходження товарів, супутні витрати та складський облік", "Wareneingang, Bezugskosten und Lagerbuchführung", "Goods received, purchasing costs and inventory records"},
				{"Продаж, дохід і собівартість реалізації", "Umsatzerlöse und Wareneinsatz", "Sales revenue and cost of goods sold"},
				{"Залишки товарів і звірка обліку з інвентаризацією", "Warenbestände und Abstimmung mit der Inventur", "Stock balances and reconciliation with stocktaking results"},
			},
			prerequisites: []string{"basic-accounting-cycle"},
		},
		{
			id: "vat", level: 2,
			title: curriculumText{"ПДВ: розрахунок, облік і документи", "Umsatzsteuer: Berechnung, Buchung und Belege", "VAT: calculations, entries and documents"},
			goal:  curriculumText{"Пов’яжете розрахунок ПДВ із проведеннями, документами та звітуванням.", "Du verknüpfst die Umsatzsteuerberechnung mit Buchungssätzen, Belegen und Meldungen.", "You’ll connect VAT calculations with accounting entries, documents and reporting."},
			topics: []curriculumText{
				{"База оподаткування, сума без ПДВ, податок і загальна сума", "Bemessungsgrundlage, Nettobetrag, Steuer und Bruttobetrag", "Tax base, net amount, VAT and gross amount"},
				{"Навчальний калькулятор ПДВ: прямий і зворотний розрахунок", "Umsatzsteuerrechner: Berechnung aus dem Netto- und dem Bruttobetrag", "Practice calculator: working out VAT from net and gross amounts"},
				{"Облік вхідного й вихідного ПДВ, документи та звірка податку", "Vorsteuer und Umsatzsteuer bei Einkauf und Verkauf, Belege und Abstimmung", "Accounting for input and output VAT, supporting documents and reconciliation"},
			},
			deTopic:       curriculumText{uk: "Відрахування вхідного ПДВ (Vorsteuer), рахунок-фактура та попередня декларація з ПДВ", de: "Vorsteuerabzug, Rechnung und Umsatzsteuer-Voranmeldung"},
			uaTopic:       curriculumText{"Податкові зобов’язання й кредит, перша подія та податкова накладна", "Umsatzsteuerverbindlichkeit, Vorsteuer, erstes Ereignis und ukrainische Steuerrechnung", "VAT liabilities and credits, the first-event rule and the Ukrainian VAT invoice"},
			prerequisites: []string{"documents-and-records", "purchases-and-sales"},
		},
		{
			id: "settlements-and-adjustments", level: 2,
			title: curriculumText{"Розрахунки, аванси, знижки та повернення", "Zahlungen, Anzahlungen, Rabatte und Rückgaben", "Settlements, advances, discounts and returns"},
			goal:  curriculumText{"Навчитеся відображати повний шлях розрахунків із контрагентами.", "Du lernst, offene Forderungen und Verbindlichkeiten vom Entstehen bis zur Zahlung oder Berichtigung zu verfolgen.", "You’ll learn to track customer and supplier balances from the initial transaction through payment or adjustment."},
			topics: []curriculumText{
				{"Дебіторська й кредиторська заборгованість та оплата", "Forderungen, Verbindlichkeiten und ihre Begleichung", "Receivables, payables and their settlement"},
				{"Надані й отримані аванси та завершення розрахунків", "Geleistete und erhaltene Anzahlungen und ihre Verrechnung", "Advances paid and received and how they are applied to the final bill"},
				{"Знижки, повернення і відповідні коригування ПДВ", "Rabatte, Rückgaben und entsprechende Umsatzsteuerberichtigungen", "Discounts, returns and related VAT adjustments"},
			},
			prerequisites: []string{"vat"},
		},
		{
			id: "owner-transactions", level: 2,
			title: curriculumText{"Операції з власником підприємства", "Geschäftsvorfälle mit dem Inhaber", "Transactions with business owners"},
			goal:  curriculumText{"Навчитеся відокремлювати кошти підприємства від особистих операцій власника.", "Du lernst, betriebliche Mittel von privaten Vorgängen des Inhabers zu trennen.", "You’ll learn to distinguish business funds from an owner’s personal transactions."},
			topics: []curriculumText{
				{"Внески власника та зміни капіталу", "Einlagen und Veränderungen des Eigenkapitals", "Owner contributions and changes in equity"},
				{"Вилучення коштів, виплати й використання майна", "Entnahmen, Ausschüttungen und Nutzung von Betriebsvermögen", "Withdrawals, distributions and use of business assets"},
				{"Відмінності обліку залежно від організаційної форми", "Unterschiede in der Buchführung je nach Rechtsform", "Accounting differences by legal form"},
			},
			deTopic:       curriculumText{uk: "Приватні внески й вилучення в одноосібного підприємця та виплати учасникам товариства", de: "Privateinlagen und Privatentnahmen beim Einzelunternehmen sowie Ausschüttungen an Gesellschafter"},
			uaTopic:       curriculumText{"Внески до капіталу, дивіденди та відмінність від особистих коштів ФОП", "Kapitaleinlagen, Dividenden und private Mittel ukrainischer Einzelunternehmer (FOP)", "Capital contributions, dividends and personal funds of Ukrainian sole proprietors (FOPs)"},
			prerequisites: []string{"basic-accounting-cycle"},
		},
		{
			id: "payroll", level: 2,
			title: curriculumText{"Зарплата та витрати роботодавця", "Lohnabrechnung und Arbeitgeberaufwand", "Payroll and employer costs"},
			goal:  curriculumText{"Пройдете шлях від нарахованої зарплати до виплати й обліку зобов’язань.", "Du gehst vom Bruttolohn bis zur Auszahlung und Buchung der Verbindlichkeiten.", "You’ll work from gross pay through payment and the recognition of liabilities."},
			topics: []curriculumText{
				{"Нарахована зарплата, утримання та сума до виплати", "Bruttolohn, Abzüge und Nettolohn", "Gross pay, deductions and net pay"},
				{"Внески роботодавця й додаткові виплати працівникам", "Arbeitgeberbeiträge und zusätzliche Leistungen an Beschäftigte", "Employer contributions and additional employee benefits"},
				{"Навчальний зарплатний калькулятор, проведення та розрахунковий документ", "Lohnrechner zum Üben, Entgeltabrechnung und Buchungssätze", "Practice payroll calculator, payslips and journal entries"},
			},
			deTopic:       curriculumText{uk: "Податок із зарплати (Lohnsteuer) та внески на соціальне страхування", de: "Lohnsteuer und Sozialversicherungsbeiträge"},
			uaTopic:       curriculumText{"ПДФО, військовий збір та ЄСВ у розрахунку й проведеннях", "Ukrainische Einkommensteuer, Militärabgabe und einheitlicher Sozialbeitrag in Abrechnung und Buchung", "Ukrainian personal income tax, military levy and unified social contribution in payroll calculations and entries"},
			prerequisites: []string{"documents-and-records", "income-expenses-and-profit"},
		},
		{
			id: "taxes-and-expenses", level: 2,
			title: curriculumText{"Податки та витрати з особливими правилами", "Betriebliche Steuern und Aufwendungen mit Sonderregeln", "Business taxes and expenses with special rules"},
			goal:  curriculumText{"Навчитеся розрізняти бухгалтерські витрати й їх податкове врахування.", "Du lernst, buchhalterischen Aufwand von seiner steuerlichen Behandlung zu unterscheiden.", "You’ll learn to distinguish how expenses are recorded from how they are treated for tax."},
			topics: []curriculumText{
				{"Основні податки підприємства та розрахунки з бюджетом", "Wichtige betriebliche Steuern und Abrechnung mit der Steuerbehörde", "Main business taxes and settlements with the tax authority"},
				{"Подарунки, представницькі витрати та відрядження", "Geschenke, Bewirtung und Dienstreisen", "Gifts, business entertainment and travel expenses"},
				{"Податкові обмеження, підтвердні документи та коригування", "Steuerliche Einschränkungen, Nachweise und Korrekturen", "Tax restrictions, supporting documents and adjustments"},
			},
			deTopic:       curriculumText{uk: "Торговий і податковий фінансовий результат у Німеччині", de: "Handelsrechtlicher und steuerlicher Gewinn in Deutschland"},
			uaTopic:       curriculumText{"Податкові різниці та правила врахування витрат в Україні", "Steuerliche Ergebnisanpassungen und Berücksichtigung von Betriebsausgaben in der Ukraine", "Tax adjustments and the treatment of business expenses in Ukraine"},
			prerequisites: []string{"basic-accounting-cycle"},
		},
		{
			id: "non-current-assets", level: 3,
			title: curriculumText{"Придбання та вибуття необоротних активів", "Zugang und Abgang von Anlagevermögen", "Buying and disposing of non-current assets"},
			goal:  curriculumText{"Навчитеся простежувати актив від придбання до продажу або списання.", "Du verfolgst einen Vermögensgegenstand vom Zugang bis zum Verkauf oder zur Ausbuchung.", "You’ll learn to trace an asset from acquisition to sale or write-off."},
			topics: []curriculumText{
				{"Визнання активу та формування первісної вартості", "Ansatz eines Vermögensgegenstands und Ermittlung der Anschaffungskosten", "Recognising an asset and determining its initial cost"},
				{"Виготовлення, поліпшення й поточний ремонт", "Herstellung, nachträgliche Verbesserungen und laufende Instandhaltung", "Construction, improvements and routine repairs"},
				{"Продаж, ліквідація та результат вибуття", "Verkauf, Ausbuchung und Abgangsergebnis", "Sale, scrapping and the gain or loss on disposal"},
			},
			prerequisites: []string{"basic-accounting-cycle", "purchases-and-sales"},
		},
		{
			id: "depreciation-and-impairment", level: 3,
			title: curriculumText{"Амортизація та зміна вартості активів", "Abschreibungen und Wertänderungen", "Depreciation and changes in asset value"},
			goal:  curriculumText{"Навчитеся розподіляти вартість активу та відображати її зменшення.", "Du lernst, die Kosten über die Nutzungsdauer zu verteilen und Wertminderungen zu erfassen.", "You’ll learn to allocate an asset’s cost over its useful life and record impairment."},
			topics: []curriculumText{
				{"Строк використання, база й методи амортизації", "Nutzungsdauer, Abschreibungsbasis und Abschreibungsmethoden", "Useful life, depreciable amount and depreciation methods"},
				{"Розрахунок амортизації та проведення", "Berechnung und Buchung von Abschreibungen", "Calculating and recording depreciation"},
				{"Зменшення корисності та відмінності бухгалтерського й податкового обліку", "Wertminderung und Unterschiede zwischen der Rechnungslegung für Handels- und Steuerzwecke", "Impairment and differences between financial and tax accounting"},
			},
			prerequisites: []string{"non-current-assets"},
		},
		{
			id: "current-assets", level: 3,
			title: curriculumText{"Оцінка запасів та інших оборотних активів", "Bewertung von Vorräten und sonstigem Umlaufvermögen", "Valuing inventory and other current assets"},
			goal:  curriculumText{"Навчитеся перевіряти облікову вартість оборотних активів перед звітуванням.", "Du lernst, die Buchwerte des Umlaufvermögens vor dem Abschluss zu überprüfen.", "You’ll learn to review the carrying amounts of current assets before preparing financial statements."},
			topics: []curriculumText{
				{"Оцінка запасів і собівартості їх вибуття", "Bewertung von Vorräten und ihrer Abgänge", "Valuing inventory and determining the cost of inventory issued or sold"},
				{"Сумнівна й безнадійна дебіторська заборгованість", "Zweifelhafte und uneinbringliche Forderungen", "Doubtful and uncollectible receivables"},
				{"Оцінка коштів, фінансових інвестицій і відповідні коригування", "Bewertung von Zahlungsmitteln und Finanzanlagen und die zugehörigen Korrekturen", "Valuing cash and investments and recording adjustments"},
			},
			prerequisites: []string{"purchases-and-sales", "settlements-and-adjustments"},
		},
		{
			id: "equity-liabilities-and-provisions", level: 3,
			title: curriculumText{"Власний капітал, зобов’язання та забезпечення", "Eigenkapital, Verbindlichkeiten und Rückstellungen", "Equity, liabilities and provisions"},
			goal:  curriculumText{"Навчитеся розрізняти джерела фінансування й оцінювати майбутні виплати.", "Du lernst, Finanzierungsquellen zu unterscheiden und künftige Zahlungen aus Verpflichtungen einzuschätzen.", "You’ll learn to distinguish sources of financing and estimate future payments on obligations."},
			topics: []curriculumText{
				{"Склад власного капіталу та зміни за період", "Bestandteile des Eigenkapitals und Veränderungen im Berichtszeitraum", "Components of equity and how they change during the period"},
				{"Поточні й довгострокові зобов’язання", "Kurz- und langfristige Verbindlichkeiten", "Current and non-current liabilities"},
				{"Забезпечення: визнання, оцінка, використання та перегляд", "Rückstellungen: Ansatz, Bewertung, Inanspruchnahme und Überprüfung", "Provisions: recognition, measurement, use and review"},
			},
			prerequisites: []string{"owner-transactions", "settlements-and-adjustments"},
		},
		{
			id: "period-adjustments", level: 3,
			title: curriculumText{"Доходи й витрати відповідного періоду", "Periodengerechte Erträge und Aufwendungen", "Income and expenses in the right period"},
			goal:  curriculumText{"Навчитеся відносити результат операції до періоду, якого вона стосується.", "Du lernst, Erträge und Aufwendungen der richtigen Periode zuzuordnen.", "You’ll learn to assign income and expenses to the periods they relate to."},
			topics: []curriculumText{
				{"Нарахування та відмінність від моменту оплати", "Periodengerechte Erfassung und Abgrenzung vom Zahlungszeitpunkt", "Accrual accounting and the difference between recognition and payment"},
				{"Передплачені витрати й отримані наперед доходи", "Vorausbezahlte Aufwendungen und im Voraus vereinnahmte Erträge", "Prepaid expenses and income received in advance"},
				{"Нараховані доходи, витрати та коригування при закритті", "Noch nicht bezahlte Erträge und Aufwendungen sowie Abschlussbuchungen", "Accrued income and expenses and period-end adjustments"},
			},
			deTopic:       curriculumText{uk: "Активні й пасивні статті розмежування періодів (Rechnungsabgrenzungsposten)", de: "Aktive und passive Rechnungsabgrenzungsposten"},
			uaTopic:       curriculumText{"Витрати й доходи майбутніх періодів за українськими правилами", "Ukrainische Konten zur Abgrenzung von Aufwendungen und Erträgen", "Ukrainian accounts for prepaid expenses and deferred income"},
			prerequisites: []string{"basic-accounting-cycle", "settlements-and-adjustments"},
		},
		{
			id: "imports-and-exports", level: 3,
			title: curriculumText{"Міжнародні операції: імпорт та експорт", "Internationale Geschäfte: Einfuhr und Ausfuhr", "International transactions: imports and exports"},
			goal:  curriculumText{"Навчитеся пов’язувати міжнародні поставки з документами, валютою та податками.", "Du lernst, Auslandslieferungen mit Belegen, Fremdwährungszahlungen und Steuern zu verknüpfen.", "You’ll learn how cross-border shipments connect to documents, foreign currency payments and tax."},
			topics: []curriculumText{
				{"Імпорт, експорт і документальне підтвердження операцій", "Einfuhr, Ausfuhr und Nachweise für Auslandsgeschäfte", "Imports, exports and supporting documents"},
				{"Валютні розрахунки та курсові різниці", "Zahlungen in Fremdwährung und Kursdifferenzen", "Foreign currency settlements and exchange differences"},
				{"Місцева специфіка ПДВ, митних платежів і міжнародних поставок", "Länderspezifische Regeln für Umsatzsteuer, Zoll und internationale Lieferungen", "Local rules on VAT, customs and international supplies"},
			},
			deTopic:       curriculumText{uk: "Внутрішньоєвропейські поставки та торгівля з країнами поза ЄС", de: "Innergemeinschaftliche Lieferungen und Handel mit Drittländern"},
			uaTopic:       curriculumText{"Митне оформлення, імпортний ПДВ та підтвердження експорту", "Zollabfertigung, Einfuhrumsatzsteuer und Ausfuhrnachweise in der Ukraine", "Customs clearance, import VAT and evidence of export in Ukraine"},
			prerequisites: []string{"settlements-and-adjustments"},
		},
		{
			id: "annual-financial-statements", level: 3,
			title: curriculumText{"Річне закриття та фінансова звітність", "Jahresabschluss und Berichterstattung", "Year-end closing and financial statements"},
			goal:  curriculumText{"Повернетеся до балансу після всіх коригувань і складете узгоджену звітність.", "Du lernst, nach den Abschlussbuchungen das Jahr abzuschließen und die Berichte aufeinander abzustimmen.", "You’ll learn to close the year after adjustments and reconcile the figures across the financial statements."},
			topics: []curriculumText{
				{"Перевірка залишків, інвентаризаційні й завершальні записи", "Bestandsprüfung, Inventurdifferenzen und Abschlussbuchungen", "Checking balances, recording inventory discrepancies and making closing entries"},
				{"Закриття доходів і витрат та складання звіту про фінансовий результат", "Abschluss der Ertrags- und Aufwandskonten und Erstellung der Gewinn- und Verlustrechnung", "Closing income and expense accounts and preparing the income statement"},
				{"Детальна структура балансу, узгодження звітів і подання", "Bilanzgliederung, Abstimmung der Berichte und Einreichung", "Balance sheet structure, reconciliation across statements and filing"},
			},
			deTopic:       curriculumText{uk: "Баланс і звіт про прибутки та збитки (GuV) за торговим правом, податкова E-Bilanz", de: "Handelsrechtliche Bilanz und Gewinn- und Verlustrechnung (GuV) sowie steuerliche E-Bilanz"},
			uaTopic:       curriculumText{"Баланс і звіт про фінансові результати за НП(С)БО та склад звітності за категорією підприємства", "Bilanz und Erfolgsrechnung nach NP(S)BO sowie Berichtsanforderungen nach Unternehmenskategorie", "Balance sheet and income statement under NP(S)BO and reporting requirements by business category"},
			prerequisites: []string{"depreciation-and-impairment", "current-assets", "equity-liabilities-and-provisions", "period-adjustments"},
		},
		{
			id: "complete-practice", level: 3,
			title: curriculumText{"Наскрізна практика: від документів до звітності", "Praxisfall: von den Belegen bis zum Abschluss", "End-to-end practice: from documents to financial statements"},
			goal:  curriculumText{"Самостійно пройдете обліковий період навчального підприємства.", "Du bearbeitest selbstständig eine Buchungsperiode für ein Beispielunternehmen.", "You’ll work through a full accounting period for a practice business."},
			topics: []curriculumText{
				{"Документи, вибір рахунків і проведення без готових підказок", "Belege auswerten, Konten auswählen und selbstständig buchen", "Reviewing source documents, selecting accounts and preparing entries independently"},
				{"Т-рахунки, розрахунки податків і контроль узгодженості", "T-Konten, Steuerberechnungen und Abstimmung der Buchungen", "T-accounts, tax calculations and checking that records reconcile"},
				{"Закриття періоду та звітність у кейсах торгівлі, послуг і виробництва", "Periodenabschluss und Berichte für Fallbeispiele aus Handel, Dienstleistungen und Produktion", "Period-end closing and reporting in retail, service and manufacturing examples"},
			},
			prerequisites: []string{"annual-financial-statements"},
		},
	}
}
