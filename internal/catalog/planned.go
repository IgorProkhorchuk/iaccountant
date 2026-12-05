package catalog

// PlannedSection describes the scope of a module whose theory is not published.
type PlannedSection struct {
	Title  string
	Topics []string
}

func PlannedSections(country, lang string) []PlannedSection {
	switch {
	case country == "de" && lang == "uk":
		return []PlannedSection{
			{Title: "Від облікових правил до перевірки записів", Topics: []string{
				"Хто веде облік і як обирають спосіб визначення результату",
				"Документи, регістри й слід від операції до електронного архіву",
				"Типова рамка та власний план рахунків підприємства",
			}},
			{Title: "Між закупівлею, продажем і ПДВ", Topics: []string{
				"Рух товарів, супутні витрати та валовий прибуток",
				"Повернення, знижки й аванси в розрахунках",
				"Рахунки-фактури, вхідний ПДВ і звірка розрахунку податку",
				"Спеціальні режими, торгівля через кордон та електронний продаж",
			}},
			{Title: "Розрахунки з власниками, персоналом і виробництвом", Topics: []string{
				"Внески, вилучення та особисте використання майна",
				"Відрядження, подарунки та інші витрати з особливим обліком",
				"Від нарахування зарплати до виплати та зобов’язань",
				"Від матеріалів і незавершеного виробництва до готової продукції",
			}},
			{Title: "Що змінюється перед річним закриттям", Topics: []string{
				"Віднесення доходів і витрат до звітного періоду",
				"Первісна вартість активів, амортизація і вибуття",
				"Оцінка запасів, дебіторки й боргів та облік забезпечень",
				"Річний баланс, результат та електронне подання балансу",
			}},
		}
	case country == "de" && lang == "de":
		return []PlannedSection{
			{Title: "Von den Buchführungsregeln zur Prüfung der Aufzeichnungen", Topics: []string{
				"Wer Bücher führt und wie die Gewinnermittlung gewählt wird",
				"Belege, Register und die Spur vom Geschäftsvorfall bis ins digitale Archiv",
				"Kontenrahmen und betrieblicher Kontenplan",
			}},
			{Title: "Zwischen Einkauf, Verkauf und Umsatzsteuer", Topics: []string{
				"Warenbewegungen, Bezugskosten und Rohgewinn",
				"Retouren, Preisnachlässe und Anzahlungen in der Abrechnung",
				"Rechnungen, Vorsteuer und Abgleich der Umsatzsteuer",
				"Sonderregelungen, grenzüberschreitender Handel und Online-Vertrieb",
			}},
			{Title: "Geschäftsvorfälle mit Inhabern, Personal und Produktion", Topics: []string{
				"Einlagen, Entnahmen und private Nutzung betrieblicher Gegenstände",
				"Reisen, Geschenke und weitere Ausgaben mit besonderer Behandlung",
				"Von der Lohnabrechnung zur Auszahlung und zu den Verbindlichkeiten",
				"Vom Material über unfertige Erzeugnisse zum fertigen Produkt",
			}},
			{Title: "Was sich vor dem Jahresabschluss ändert", Topics: []string{
				"Erträge und Aufwendungen der richtigen Periode zuordnen",
				"Anschaffungskosten, Abschreibung und Abgang von Vermögenswerten",
				"Vorräte, Forderungen, Schulden und Rückstellungen beurteilen",
				"Bilanz, Jahresergebnis und elektronische Bilanzübermittlung",
			}},
		}
	case country == "ua" && lang == "uk":
		return []PlannedSection{
			{Title: "Операційний цикл і майно підприємства", Topics: []string{
				"Запаси від придбання до списання собівартості",
				"Продаж, заборгованість і розрахунки за авансами",
				"Початкова вартість, амортизація та вибуття основних засобів",
			}},
			{Title: "Податки в операціях та виплати працівникам", Topics: []string{
				"Від господарської події до обліку ПДВ та коригування",
				"Від нарахування зарплати до утримань і виплати",
				"Як бухгалтерський результат пов’язаний із податком на прибуток",
			}},
			{Title: "Коригування періоду та підготовка звітності", Topics: []string{
				"Належний період для операцій і відображення забезпечень",
				"Інвентаризаційні розбіжності та виправлення помилок",
				"Зіставлення балансу, фінансових результатів і спрощених форм",
			}},
		}
	case country == "ua" && lang == "de":
		return []PlannedSection{
			{Title: "Betriebszyklus und Sachvermögen", Topics: []string{
				"Vorräte vom Einkauf bis zur Erfassung des Verbrauchs",
				"Verkauf, offene Posten und Abrechnung von Anzahlungen",
				"Anschaffungswert, Abschreibungen und Abgang von Sachanlagen",
			}},
			{Title: "Steuern auf Geschäftsvorfälle und Zahlungen an Beschäftigte", Topics: []string{
				"Vom Geschäftsvorfall zur Erfassung und Berichtigung der Umsatzsteuer",
				"Vom Bruttolohn über die Abzüge zur Auszahlung",
				"Wie das Buchführungsergebnis mit der Gewinnsteuer zusammenhängt",
			}},
			{Title: "Periodenkorrekturen und Vorbereitung der Berichte", Topics: []string{
				"Geschäftsvorfälle der richtigen Periode zuordnen und Rückstellungen erfassen",
				"Inventurdifferenzen und Fehlerkorrekturen verbuchen",
				"Bilanz, Ergebnisrechnung und vereinfachte Berichtsformen einordnen",
			}},
		}
	case country == "ua" && lang == "en":
		return []PlannedSection{
			{Title: "The operating cycle and business assets", Topics: []string{
				"Inventory from purchase through to recognition of its cost",
				"Sales, outstanding balances and settlement of advances",
				"Initial cost, depreciation and disposal of fixed assets",
			}},
			{Title: "Taxes on transactions and payments to employees", Topics: []string{
				"From a transaction to VAT recording and adjustments",
				"From gross pay through deductions to the amount paid",
				"How the accounting result relates to corporate income tax",
			}},
			{Title: "Period adjustments and preparing financial statements", Topics: []string{
				"Assign transactions to the correct period and record provisions",
				"Account for stocktaking differences and correct errors",
				"Relate the balance sheet and results to simplified reporting formats",
			}},
		}
	}
	return nil
}
