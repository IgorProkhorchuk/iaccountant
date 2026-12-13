package web

type languageMenu struct {
	label, currentLabel, currentName string
	options                          []languageOption
}

type languageOption struct {
	tag, name, href string
	current         bool
}

func pageLanguageMenu(locale string, pathForLocale func(string) string) languageMenu {
	menu := languageMenu{label: homeText(locale).languages}
	for _, language := range homeLanguages() {
		option := languageOption{tag: language.tag, name: language.name, href: pathForLocale(language.tag)}
		if language.tag == locale {
			option.current = true
			menu.currentLabel = language.label
			menu.currentName = language.name
		} else if option.href == "" {
			continue
		}
		menu.options = append(menu.options, option)
	}
	return menu
}
