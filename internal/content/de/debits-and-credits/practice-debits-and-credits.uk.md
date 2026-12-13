{
"schema_version": 1,
"type": "posting",
"id": "de-b1-bank-loan",
"version": 1,
"jurisdiction": "deutschland",
"locale": "uk",
"title": "Проведення банківської позики",
"status": "draft",
"lesson_id": "de-b1",
"accounts": [
{ "id": "bank", "label": "Банк" },
{ "id": "loan", "label": "Банківська позика" },
{ "id": "capital", "label": "Власний капітал" },
{ "id": "expenses", "label": "Витрати" },
{ "id": "cash", "label": "Каса" }
],
"grading": {
"currency": "EUR",
"answer_lines": [
{ "account_id": "bank", "side": "debit", "amount_minor": 46000 },
{ "account_id": "loan", "side": "credit", "amount_minor": 46000 }
]
}
}

Підприємство отримало банківську позику на 460 EUR. Кошти надійшли на банківський рахунок.

Склади проведення з двох рядків. У кожному рядку обери рахунок, сторону й суму.

<!-- hint -->

Визнач, де збільшилися кошти та яке зобов’язання виникло. Один рядок відображає зміну активу, другий — зміну зобов’язання.

<!-- solution -->

1. Дебет рахунку «Банк» на 460 EUR. Кошти на рахунку збільшилися.
2. Кредит рахунку «Банківська позика» на 460 EUR. Борг перед банком збільшився.
