package web

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"strconv"

	"github.com/a-h/templ"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"

	"iaccountant/internal/content"
	"iaccountant/internal/practice"
)

type theoryFormView struct {
	id, version, feedbackID string
	intro                   []templ.Component
	questions               []theoryQuestionView
	message                 string
	score                   string
	solution                templ.Component
}

type theoryQuestionView struct {
	field            string
	title            templ.Component
	context, options []templ.Component
	selected         int
	feedback         string
}

func newTheoryForm(exercise content.Practice, number int) (theoryFormView, error) {
	form := theoryFormView{
		id: exercise.ID, version: strconv.Itoa(exercise.Version),
		feedbackID: "practice-result-" + strconv.Itoa(number),
	}
	source := []byte(exercise.Body)
	document := goldmark.DefaultParser().Parse(text.NewReader(source))
	renderer := goldmark.DefaultRenderer()
	renderNode := func(node ast.Node) templ.Component {
		var html bytes.Buffer
		err := renderer.Render(&html, source, node)
		return templ.Raw(html.String(), err)
	}
	renderInline := func(node ast.Node) templ.Component {
		var html bytes.Buffer
		for child := node.FirstChild(); child != nil; child = child.NextSibling() {
			if err := renderer.Render(&html, source, child); err != nil {
				return templ.Raw("", err)
			}
		}
		return templ.Raw(html.String())
	}

	for node := document.FirstChild(); node != nil; node = node.NextSibling() {
		if heading, ok := node.(*ast.Heading); ok && heading.Level == 2 {
			form.questions = append(form.questions, theoryQuestionView{
				field: "answer-" + strconv.Itoa(len(form.questions)+1),
				title: renderInline(heading),
			})
			continue
		}
		if len(form.questions) == 0 {
			form.intro = append(form.intro, renderNode(node))
			continue
		}
		question := &form.questions[len(form.questions)-1]
		if len(question.options) > 0 {
			return theoryFormView{}, fmt.Errorf("exercise %q: expected a new question after the choices", exercise.ID)
		}
		list, isList := node.(*ast.List)
		if !isList || !list.IsOrdered() {
			question.context = append(question.context, renderNode(node))
			continue
		}
		for item := list.FirstChild(); item != nil; item = item.NextSibling() {
			block := item.FirstChild()
			if block == nil || !block.HasChildren() || block.NextSibling() != nil {
				return theoryFormView{}, fmt.Errorf("exercise %q: expected one line of Markdown per choice", exercise.ID)
			}
			question.options = append(question.options, renderInline(block))
		}
	}
	if len(form.questions) == 0 {
		return theoryFormView{}, fmt.Errorf("exercise %q: no questions", exercise.ID)
	}
	for _, question := range form.questions {
		if len(question.options) < 2 {
			return theoryFormView{}, fmt.Errorf("exercise %q: each question needs at least two choices", exercise.ID)
		}
	}
	return form, nil
}

func (form *theoryFormView) grade(values url.Values, key []int, solution string, labels theoryLabels) error {
	optionCounts := make([]int, len(form.questions))
	answers := make([]int, len(form.questions))
	var malformed bool
	for i := range form.questions {
		question := &form.questions[i]
		optionCounts[i] = len(question.options)
		picks := values[question.field]
		if len(picks) == 0 {
			continue
		}
		answer, err := strconv.Atoi(picks[0])
		if len(picks) != 1 || err != nil || answer < 1 || answer > optionCounts[i] {
			malformed = true
			continue
		}
		question.selected = answer
		answers[i] = answer
	}
	if malformed {
		form.message = labels.invalid
		return nil
	}

	result, err := practice.GradeTheory(optionCounts, key, answers)
	if errors.Is(err, practice.ErrNoTheoryAnswer) {
		form.message = labels.empty
		return nil
	}
	if err != nil {
		return err
	}
	form.score = fmt.Sprintf("%s %d/%d", labels.result, result.Score, len(form.questions))
	for i, outcome := range result.Outcomes {
		switch outcome {
		case practice.TheoryCorrect:
			form.questions[i].feedback = labels.correct
		case practice.TheoryIncorrect:
			form.questions[i].feedback = labels.incorrect
		case practice.TheoryUnanswered:
			form.questions[i].feedback = labels.unanswered
		}
	}
	form.solution = markdownComponent(solution)
	return nil
}

type theoryLabels struct {
	submit, result, solution       string
	correct, incorrect, unanswered string
	empty, invalid                 string
}

func theoryText(locale string) theoryLabels {
	switch locale {
	case "de":
		return theoryLabels{
			submit: "Antworten prüfen", result: "Ergebnis", solution: "Lösung",
			correct: "Richtig", incorrect: "Falsch", unanswered: "Unbeantwortet",
			empty: "Beantworte mindestens eine Frage.", invalid: "Wähle zu jeder beantworteten Frage eine der angezeigten Optionen.",
		}
	case "en":
		return theoryLabels{
			submit: "Check answers", result: "Result", solution: "Solution",
			correct: "Correct", incorrect: "Incorrect", unanswered: "Unanswered",
			empty: "Answer at least one question.", invalid: "Choose an option shown for each question you answer.",
		}
	default:
		return theoryLabels{
			submit: "Перевірити відповіді", result: "Результат", solution: "Розбір",
			correct: "Правильно", incorrect: "Помилка", unanswered: "Без відповіді",
			empty: "Дай відповідь хоча б на одне запитання.", invalid: "Обери один із запропонованих варіантів для кожного запитання, на яке відповідаєш.",
		}
	}
}
