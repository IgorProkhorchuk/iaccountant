package catalog

import "slices"

// Course identifies an accounting curriculum independently of its translations.
type Course struct {
	Slug         string
	Jurisdiction string
	Languages    []string
}

func Courses() []Course {
	return []Course{
		{Slug: "german-accounting", Jurisdiction: "de", Languages: []string{"de", "uk"}},
		{Slug: "ukrainian-accounting", Jurisdiction: "ua", Languages: []string{"uk", "de", "en"}},
	}
}

func FindCourse(slug string) (Course, bool) {
	for _, course := range Courses() {
		if course.Slug == slug {
			return course, true
		}
	}
	return Course{}, false
}

func (c Course) SupportsLanguage(lang string) bool {
	return slices.Contains(c.Languages, lang)
}
