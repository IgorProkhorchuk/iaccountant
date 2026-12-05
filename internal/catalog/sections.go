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
	Theory []string
}

// Sections returns the basic modules in course order. An unsupported country
// and language pair has no sections.
func Sections(country, lang string) []Section {
	switch {
	case country == "de" && lang == "uk":
		return []Section{
			{ID: "a", Slug: germanDocumentsSlug, Title: "Документи, інвентаризація та баланс", Theory: []string{
				"Почни з господарської операції та документа, який її підтверджує. З документа (Beleg) визнач дату, суму й причину руху коштів. Наприклад, рахунок постачальника показує, за що підприємство має заплатити.",
				"Під час інвентаризації звіряють фактичні залишки з обліком. Наприклад, перераховують гроші в касі й фіксують розбіжність. Баланс (Bilanz) показує на певну дату, які активи має підприємство і за рахунок яких зобов’язань та власного капіталу вони профінансовані.",
			}},
			{ID: "b", Slug: germanDebitsAndCreditsSlug, Title: "Дебет і кредит", Theory: []string{
				"Дебет (Soll) — ліва сторона рахунку, кредит (Haben) — права. Активний рахунок збільшується за дебетом і зменшується за кредитом. Для рахунку зобов’язань порядок зворотний.",
				"Клієнт погасив борг і переказав 120 EUR на банківський рахунок підприємства. Актив «Банк» збільшився, тому його дебетують. Дебіторська заборгованість зменшилася, тому її кредитують. Підсумок дебету й кредиту дорівнює 120 EUR.",
			}},
			{ID: "c", Slug: germanClosingSlug, Title: "Доходи, витрати та закриття рахунків", Theory: []string{
				"Рахунки доходів і витрат показують, як формується результат за період. У навчальному прикладі 900 EUR доходу й 600 EUR витрат дають прибуток 300 EUR.",
				"Під час закриття періоду обороти доходів і витрат зводять до фінансового результату. Для балансових рахунків визначають кінцевий залишок: він показує, що підприємство має або винне на кінець періоду.",
			}},
		}
	case country == "de" && lang == "de":
		return []Section{
			{ID: "a", Slug: germanDocumentsSlug, Title: "Belege, Inventur und Bilanz", Theory: []string{
				"Beginne mit dem Geschäftsvorfall und dem Beleg, der ihn dokumentiert. Entnimm dem Beleg das Datum, den Betrag und den Grund der Buchung. Eine Lieferantenrechnung zeigt zum Beispiel, wofür das Unternehmen zahlen muss.",
				"Bei der Inventur vergleichst du tatsächliche Bestände mit den Buchwerten. Zähle zum Beispiel den Kassenbestand und halte eine Abweichung fest. Die Bilanz zeigt zu einem Stichtag das Vermögen auf der einen Seite und die Finanzierung durch Eigenkapital und Schulden auf der anderen Seite.",
			}},
			{ID: "b", Slug: germanDebitsAndCreditsSlug, Title: "Soll und Haben", Theory: []string{
				"Soll ist die linke, Haben die rechte Seite eines Kontos. Ein Aktivkonto nimmt im Soll zu und im Haben ab. Bei Verbindlichkeiten gilt die umgekehrte Zuordnung.",
				"Ein Kunde begleicht eine offene Rechnung und überweist 120 EUR auf das Bankkonto des Unternehmens. Das Bankguthaben nimmt zu und wird im Soll gebucht. Die Forderung nimmt ab und wird im Haben gebucht. Die Beträge auf beiden Seiten betragen 120 EUR.",
			}},
			{ID: "c", Slug: germanClosingSlug, Title: "Erträge, Aufwendungen und Kontenabschluss", Theory: []string{
				"Ertrags- und Aufwandskonten zeigen, wie das Ergebnis einer Periode entsteht. Im Lernbeispiel ergeben 900 EUR Ertrag und 600 EUR Aufwand einen Gewinn von 300 EUR.",
				"Beim Periodenabschluss werden Erträge und Aufwendungen zum Ergebnis zusammengeführt. Bei den Bestandskonten ermittelst du die Schlusssalden: Sie zeigen, welche Vermögenswerte und Schulden am Periodenende bestehen.",
			}},
		}
	case country == "ua" && lang == "uk":
		return []Section{
			{ID: "a", Slug: ukrainianDocumentsSlug, Title: "Первинні документи й регістри", Theory: []string{
				"Первинний документ описує факт господарської операції. Наприклад, щоб відобразити отримання матеріалів, спочатку знайди в накладній, що надійшло, коли, від кого та на яку суму.",
				"Обліковий регістр упорядковує записи про операції. Під час перевірки пройди шлях від запису до документа й назад: це допоможе помітити пропуск, повтор або суму, що не збігається.",
			}},
			{ID: "b", Slug: ukrainianDoubleEntrySlug, Title: "План рахунків та подвійний запис", Theory: []string{
				"План рахунків групує операції за тим, що змінилося. Субрахунок деталізує ширшу групу. Щоб вибрати рахунок, спочатку назви об’єкт обліку, наприклад запаси або кошти в банку.",
				"Уяви, що підприємство отримало офісне приладдя вартістю 800 UAH і одразу оплатило його з банківського рахунку. У цій навчальній моделі запаси збільшуються за дебетом, а кошти в банку зменшуються за кредитом. Обидві сторони запису становлять 800 UAH.",
			}},
			{ID: "c", Slug: ukrainianTrialBalanceSlug, Title: "Оборотно-сальдова відомість і баланс", Theory: []string{
				"Оборотно-сальдова відомість збирає початкові залишки, обороти за дебетом і кредитом та кінцеві залишки. За нею можна звірити записи перед тим, як перенести відповідні залишки до балансу.",
				"Результат періоду визначають зіставленням доходів і витрат. У спрощеному прикладі 5 000 UAH доходу й 3 200 UAH витрат дають прибуток 1 800 UAH. Далі перевір, як результат відображається у власному капіталі.",
			}},
		}
	case country == "ua" && lang == "de":
		return []Section{
			{ID: "a", Slug: ukrainianDocumentsSlug, Title: "Belege und Buchungsregister", Theory: []string{
				"Ein Beleg dokumentiert einen Geschäftsvorfall. Lies bei einer Materiallieferung zuerst ab, was eingegangen ist, wann die Lieferung stattfand, wer geliefert hat und zu welchem Betrag.",
				"Ein Buchungsregister ordnet die Einträge. Folge bei einer Kontrolle dem Weg von der Buchung zum Beleg und zurück. So erkennst du fehlende Einträge, doppelte Buchungen oder abweichende Beträge.",
			}},
			{ID: "b", Slug: ukrainianDoubleEntrySlug, Title: "Kontenplan und doppelte Buchführung", Theory: []string{
				"Der Kontenplan ordnet Geschäftsvorfälle nach dem betroffenen Gegenstand. Ein Unterkonto unterteilt eine größere Gruppe. Bestimme zuerst, was sich ändert, etwa Vorräte oder Bankguthaben.",
				"Ein Unternehmen erhält Büromaterial im Wert von 800 UAH und bezahlt sofort per Banküberweisung. In diesem Lernmodell nehmen die Vorräte im Soll zu und das Bankguthaben im Haben ab. Auf beiden Seiten werden 800 UAH gebucht.",
			}},
			{ID: "c", Slug: ukrainianTrialBalanceSlug, Title: "Summen- und Saldenliste und Bilanz", Theory: []string{
				"Die Summen- und Saldenliste erfasst Anfangssalden, Soll- und Habenumsätze und Schlusssalden. Mit ihr prüfst du die Buchungen, bevor du die entsprechenden Salden in die Bilanz übernimmst.",
				"Das Periodenergebnis ergibt sich aus Erträgen und Aufwendungen. Im vereinfachten Lernbeispiel ergeben 5 000 UAH Ertrag und 3 200 UAH Aufwand einen Gewinn von 1 800 UAH. Prüfe anschließend, wie sich das Ergebnis im Eigenkapital widerspiegelt.",
			}},
		}
	case country == "ua" && lang == "en":
		return []Section{
			{ID: "a", Slug: ukrainianDocumentsSlug, Title: "Source documents and registers", Theory: []string{
				"A source document records a business event. To record a delivery of materials, first find what arrived, the date, who supplied it and the amount on the document.",
				"An accounting register organises entries. When checking a transaction, trace the record to its document and back again. This helps you spot missing or duplicate entries and mismatched amounts.",
			}},
			{ID: "b", Slug: ukrainianDoubleEntrySlug, Title: "The chart of accounts and double entry", Theory: []string{
				"The chart of accounts groups transactions by what changed. A subaccount adds detail within a larger group. Start by identifying the item involved, such as inventory or cash at bank.",
				"A company receives office supplies worth 800 UAH and pays immediately from its bank account. In this example, debit inventory to record the increase and credit cash at bank to record the decrease. Both sides of the entry are 800 UAH.",
			}},
			{ID: "c", Slug: ukrainianTrialBalanceSlug, Title: "The trial balance and balance sheet", Theory: []string{
				"A trial balance brings together opening balances, debit and credit activity and closing balances. Use it to check the records before transferring relevant balances to the balance sheet.",
				"Compare income and expenses to work out the result for the period. In a simple example, income of 5,000 UAH and expenses of 3,200 UAH give a profit of 1,800 UAH. Then check how the result is reflected in equity.",
			}},
		}
	}
	return nil
}
