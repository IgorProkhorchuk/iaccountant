package catalog

const (
	germanDocumentsSlug        = "documents-inventory-and-balance"
	germanDebitsAndCreditsSlug = "debits-and-credits"
	germanClosingSlug          = "income-expenses-and-closing"
	ukrainianDocumentsSlug     = "source-documents-and-registers"
	ukrainianDoubleEntrySlug   = "chart-of-accounts-and-double-entry"
	ukrainianTrialBalanceSlug  = "trial-balance-and-balance-sheet"
)

// Section is a localized introduction to one course module.
type Section struct {
	ID     string
	Slug   string
	Title  string
	Topics []string
	Theory []string
}

// Sections returns the basic modules in course order. An unsupported country
// and language pair has no sections.
func Sections(country, lang string) []Section {
	switch {
	case country == "de" && lang == "uk":
		return []Section{
			{ID: "a", Slug: germanDocumentsSlug, Title: "Документи, інвентаризація та баланс", Topics: []string{
				"Від господарської події до облікового запису",
				"Фактичні залишки та їх звірка з обліком",
				"Активи, власний капітал і борги на дату балансу",
			}, Theory: []string{
				"Почни з господарської операції та документа, який її підтверджує. З документа (Beleg) визнач дату, суму й причину руху коштів. Наприклад, рахунок постачальника показує, за що підприємство має заплатити.",
				"Під час інвентаризації звіряють фактичні залишки з обліком. Наприклад, перераховують гроші в касі й фіксують розбіжність. Баланс (Bilanz) показує на певну дату, які активи має підприємство і за рахунок яких зобов’язань та власного капіталу вони профінансовані.",
			}},
			{ID: "b", Slug: germanDebitsAndCreditsSlug, Title: "Дебет і кредит", Topics: []string{
				"Як активи й зобов’язання змінюються на рахунках",
				"Вибір рахунків і сторін проведення",
				"Погашення заборгованості та перевірка рівності сум",
				"Операції з кількома рядками й кошти в дорозі",
			}, Theory: []string{
				"Дебет (Soll) — ліва сторона рахунку, кредит (Haben) — права. Активний рахунок збільшується за дебетом і зменшується за кредитом. Для рахунку зобов’язань порядок зворотний.",
				"Клієнт погасив борг і переказав 120 EUR на банківський рахунок підприємства. Актив «Банк» збільшився, тому його дебетують. Дебіторська заборгованість зменшилася, тому її кредитують. Підсумок дебету й кредиту дорівнює 120 EUR.",
			}},
			{ID: "c", Slug: germanClosingSlug, Title: "Доходи, витрати та закриття рахунків", Topics: []string{
				"Як доходи й витрати утворюють фінансовий результат",
				"Від початкового балансу до оборотів на Т-рахунках",
				"Закриття рахунків і складання кінцевого балансу",
			}, Theory: []string{
				"Рахунки доходів і витрат показують, як формується результат за період. У навчальному прикладі 900 EUR доходу й 600 EUR витрат дають прибуток 300 EUR.",
				"Під час закриття періоду обороти доходів і витрат зводять до фінансового результату. Для балансових рахунків визначають кінцевий залишок: він показує, що підприємство має або винне на кінець періоду.",
			}},
		}
	case country == "de" && lang == "de":
		return []Section{
			{ID: "a", Slug: germanDocumentsSlug, Title: "Belege, Inventur und Bilanz", Topics: []string{
				"Vom Geschäftsvorfall über den Beleg zur Buchung",
				"Tatsächliche Bestände mit den Buchwerten abgleichen",
				"Vermögen, Eigenkapital und Schulden am Bilanzstichtag",
			}, Theory: []string{
				"Beginne mit dem Geschäftsvorfall und dem Beleg, der ihn dokumentiert. Entnimm dem Beleg das Datum, den Betrag und den Grund der Buchung. Eine Lieferantenrechnung zeigt zum Beispiel, wofür das Unternehmen zahlen muss.",
				"Bei der Inventur vergleichst du tatsächliche Bestände mit den Buchwerten. Zähle zum Beispiel den Kassenbestand und halte eine Abweichung fest. Die Bilanz zeigt zu einem Stichtag das Vermögen auf der einen Seite und die Finanzierung durch Eigenkapital und Schulden auf der anderen Seite.",
			}},
			{ID: "b", Slug: germanDebitsAndCreditsSlug, Title: "Soll und Haben", Topics: []string{
				"Wie sich Vermögen und Schulden auf Konten verändern",
				"Konten und Buchungsseiten auswählen",
				"Zahlungseingänge verbuchen und Buchungssummen prüfen",
				"Mehrere Buchungspositionen und Geldtransit bei versetzten Zahlungstagen",
			}, Theory: []string{
				"Soll ist die linke, Haben die rechte Seite eines Kontos. Ein Aktivkonto nimmt im Soll zu und im Haben ab. Bei Verbindlichkeiten gilt die umgekehrte Zuordnung.",
				"Ein Kunde begleicht eine offene Rechnung und überweist 120 EUR auf das Bankkonto des Unternehmens. Das Bankguthaben nimmt zu und wird im Soll gebucht. Die Forderung nimmt ab und wird im Haben gebucht. Die Beträge auf beiden Seiten betragen 120 EUR.",
			}},
			{ID: "c", Slug: germanClosingSlug, Title: "Erträge, Aufwendungen und Kontenabschluss", Topics: []string{
				"Das Ergebnis aus Erträgen und Aufwendungen ermitteln",
				"Von der Eröffnungsbilanz zu den Bewegungen auf T-Konten",
				"Konten abschließen und die Schlussbilanz aufstellen",
			}, Theory: []string{
				"Ertrags- und Aufwandskonten zeigen, wie das Ergebnis einer Periode entsteht. Im Lernbeispiel ergeben 900 EUR Ertrag und 600 EUR Aufwand einen Gewinn von 300 EUR.",
				"Beim Periodenabschluss werden Erträge und Aufwendungen zum Ergebnis zusammengeführt. Bei den Bestandskonten ermittelst du die Schlusssalden: Sie zeigen, welche Vermögenswerte und Schulden am Periodenende bestehen.",
			}},
		}
	case country == "ua" && lang == "uk":
		return []Section{
			{ID: "a", Slug: ukrainianDocumentsSlug, Title: "Первинні документи й регістри", Topics: []string{
				"Як первинний документ підтверджує господарську операцію",
				"Облікові регістри та пошук запису за документом",
				"Інвентаризаційні дані для балансу",
			}, Theory: []string{
				"Первинний документ описує факт господарської операції. Наприклад, щоб відобразити отримання матеріалів, спочатку знайди в накладній, що надійшло, коли, від кого та на яку суму.",
				"Обліковий регістр упорядковує записи про операції. Під час перевірки пройди шлях від запису до документа й назад: це допоможе помітити пропуск, повтор або суму, що не збігається.",
			}},
			{ID: "b", Slug: ukrainianDoubleEntrySlug, Title: "План рахунків та подвійний запис", Topics: []string{
				"Вибір рахунку й субрахунку за змістом операції",
				"Дебет і кредит на прикладі оплати запасів",
				"Рух між касою та банком і кошти в дорозі",
			}, Theory: []string{
				"План рахунків групує операції за тим, що змінилося. Субрахунок деталізує ширшу групу. Щоб вибрати рахунок, спочатку назви об’єкт обліку, наприклад запаси або кошти в банку.",
				"Уяви, що підприємство отримало офісне приладдя вартістю 800 UAH і одразу оплатило його з банківського рахунку. У цій навчальній моделі запаси збільшуються за дебетом, а кошти в банку зменшуються за кредитом. Обидві сторони запису становлять 800 UAH.",
			}},
			{ID: "c", Slug: ukrainianTrialBalanceSlug, Title: "Оборотно-сальдова відомість і баланс", Topics: []string{
				"Доходи, витрати та результат за період",
				"Перевірка оборотів і залишків за рахунками",
				"Як залишки з рахунків потрапляють до балансу",
			}, Theory: []string{
				"Оборотно-сальдова відомість збирає початкові залишки, обороти за дебетом і кредитом та кінцеві залишки. За нею можна звірити записи перед тим, як перенести відповідні залишки до балансу.",
				"Результат періоду визначають зіставленням доходів і витрат. У спрощеному прикладі 5 000 UAH доходу й 3 200 UAH витрат дають прибуток 1 800 UAH. Далі перевір, як результат відображається у власному капіталі.",
			}},
		}
	case country == "ua" && lang == "de":
		return []Section{
			{ID: "a", Slug: ukrainianDocumentsSlug, Title: "Belege und Buchungsregister", Topics: []string{
				"Wie ein Beleg einen Geschäftsvorfall dokumentiert",
				"Register führen und Buchungen anhand des Belegs nachvollziehen",
				"Inventurdaten für die Bilanz nutzen",
			}, Theory: []string{
				"Ein Beleg dokumentiert einen Geschäftsvorfall. Lies bei einer Materiallieferung zuerst ab, was eingegangen ist, wann die Lieferung stattfand, wer geliefert hat und zu welchem Betrag.",
				"Ein Buchungsregister ordnet die Einträge. Folge bei einer Kontrolle dem Weg von der Buchung zum Beleg und zurück. So erkennst du fehlende Einträge, doppelte Buchungen oder abweichende Beträge.",
			}},
			{ID: "b", Slug: ukrainianDoubleEntrySlug, Title: "Kontenplan und doppelte Buchführung", Topics: []string{
				"Konto und Unterkonto nach dem Geschäftsvorfall auswählen",
				"Soll und Haben am Beispiel eines Vorratskaufs",
				"Geld zwischen Kasse und Bank sowie Geld unterwegs erfassen",
			}, Theory: []string{
				"Der Kontenplan ordnet Geschäftsvorfälle nach dem betroffenen Gegenstand. Ein Unterkonto unterteilt eine größere Gruppe. Bestimme zuerst, was sich ändert, etwa Vorräte oder Bankguthaben.",
				"Ein Unternehmen erhält Büromaterial im Wert von 800 UAH und bezahlt sofort per Banküberweisung. In diesem Lernmodell nehmen die Vorräte im Soll zu und das Bankguthaben im Haben ab. Auf beiden Seiten werden 800 UAH gebucht.",
			}},
			{ID: "c", Slug: ukrainianTrialBalanceSlug, Title: "Summen- und Saldenliste und Bilanz", Topics: []string{
				"Erträge, Aufwendungen und das Periodenergebnis",
				"Kontobewegungen und Salden kontrollieren",
				"Wie Kontensalden in die Bilanz einfließen",
			}, Theory: []string{
				"Die Summen- und Saldenliste erfasst Anfangssalden, Soll- und Habenumsätze und Schlusssalden. Mit ihr prüfst du die Buchungen, bevor du die entsprechenden Salden in die Bilanz übernimmst.",
				"Das Periodenergebnis ergibt sich aus Erträgen und Aufwendungen. Im vereinfachten Lernbeispiel ergeben 5 000 UAH Ertrag und 3 200 UAH Aufwand einen Gewinn von 1 800 UAH. Prüfe anschließend, wie sich das Ergebnis im Eigenkapital widerspiegelt.",
			}},
		}
	case country == "ua" && lang == "en":
		return []Section{
			{ID: "a", Slug: ukrainianDocumentsSlug, Title: "Source documents and registers", Topics: []string{
				"How a source document supports a transaction",
				"Trace an entry from the register back to its document",
				"Use stocktaking records in the balance sheet",
			}, Theory: []string{
				"A source document records a business event. To record a delivery of materials, first find what arrived, the date, who supplied it and the amount on the document.",
				"An accounting register organises entries. When checking a transaction, trace the record to its document and back again. This helps you spot missing or duplicate entries and mismatched amounts.",
			}},
			{ID: "b", Slug: ukrainianDoubleEntrySlug, Title: "The chart of accounts and double entry", Topics: []string{
				"Choose an account and subaccount for a transaction",
				"Debit and credit entries for an inventory purchase",
				"Transfers between cash and bank, including cash in transit",
			}, Theory: []string{
				"The chart of accounts groups transactions by what changed. A subaccount adds detail within a larger group. Start by identifying the item involved, such as inventory or cash at bank.",
				"A company receives office supplies worth 800 UAH and pays immediately from its bank account. In this example, debit inventory to record the increase and credit cash at bank to record the decrease. Both sides of the entry are 800 UAH.",
			}},
			{ID: "c", Slug: ukrainianTrialBalanceSlug, Title: "The trial balance and balance sheet", Topics: []string{
				"Income, expenses and the result for a period",
				"Check account activity and closing balances",
				"Trace closing balances to the balance sheet",
			}, Theory: []string{
				"A trial balance brings together opening balances, debit and credit activity and closing balances. Use it to check the records before transferring relevant balances to the balance sheet.",
				"Compare income and expenses to work out the result for the period. In a simple example, income of 5,000 UAH and expenses of 3,200 UAH give a profit of 1,800 UAH. Then check how the result is reflected in equity.",
			}},
		}
	}
	return nil
}
