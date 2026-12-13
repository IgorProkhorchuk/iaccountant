package web

import "iaccountant/internal/catalog"

const bankLoanExercisePath = "/uk/exercises/german-bank-loan-posting"

func homePath(locale string) string {
	return "/" + locale
}

func courseSelectionPath(locale string) string {
	return homePath(locale) + "/courses"
}

func coursePath(locale, courseSlug string) string {
	return courseSelectionPath(locale) + "/" + courseSlug
}

func courseEntryPath(locale string, course catalog.Course) string {
	if !course.SupportsLanguage(locale) {
		return courseLanguagePath(locale, course.Slug)
	}
	return coursePath(locale, course.Slug)
}

func courseLanguagePath(locale, courseSlug string) string {
	return coursePath(locale, courseSlug) + "/languages"
}

func sectionPath(locale, courseSlug, sectionSlug string) string {
	return coursePath(locale, courseSlug) + "/sections/" + sectionSlug
}

func practicePath(locale, courseSlug, sectionSlug string) string {
	return sectionPath(locale, courseSlug, sectionSlug) + "/practice"
}
