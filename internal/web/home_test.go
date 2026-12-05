package web

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHomeRouteUsesLanguageNamedInTheURL(t *testing.T) {
	tests := []struct {
		name, path, acceptLanguage, lang, heading string
	}{
		{"German path", "/de", "fr-FR, en;q=0.5", "de", "Buchhaltung praktisch lernen"},
		{"Ukrainian path overrides browser", "/uk", "de", "uk", "Бухгалтерський облік на практиці"},
		{"English path overrides query and browser", "/en?lang=uk", "de", "en", "Learn accounting by doing"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, tt.path, nil)
			request.Header.Set("Accept-Language", tt.acceptLanguage)
			response := httptest.NewRecorder()
			NewRouter().ServeHTTP(response, request)

			if response.Code != http.StatusOK {
				t.Fatalf("GET %s = %d, want 200", tt.path, response.Code)
			}
			body := response.Body.String()
			if !strings.Contains(body, `<html lang="`+tt.lang+`">`) || !strings.Contains(body, tt.heading) {
				t.Errorf("GET %s should render the %s headline and declare the page language", tt.path, tt.lang)
			}
		})
	}
}

func TestHomeAssetsAreServed(t *testing.T) {
	for _, asset := range []struct{ path, mediaType string }{
		{"/assets/home.css", "text/css"},
		{"/assets/home-hero.jpg", "image/jpeg"},
	} {
		t.Run(asset.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			NewRouter().ServeHTTP(response, httptest.NewRequest(http.MethodGet, asset.path, nil))
			if response.Code != http.StatusOK {
				t.Fatalf("GET %s = %d, want 200", asset.path, response.Code)
			}
			if !strings.HasPrefix(response.Header().Get("Content-Type"), asset.mediaType) || response.Body.Len() == 0 {
				t.Errorf("GET %s should serve a nonempty %s asset", asset.path, asset.mediaType)
			}
		})
	}
}

func TestHomeTemplateStartsWithCountrySelection(t *testing.T) {
	for _, language := range homeLanguages() {
		t.Run(language.tag, func(t *testing.T) {
			var body bytes.Buffer
			if err := homePage(language.tag, homeText(language.tag)).Render(t.Context(), &body); err != nil {
				t.Fatal(err)
			}

			page := body.String()
			for _, target := range []string{
				`href="/` + language.tag + `/courses"`, `href="/uk"`, `href="/de"`, `href="/en"`,
			} {
				if !strings.Contains(page, target) {
					t.Errorf("missing navigation target %s", target)
				}
			}
			for _, shortcut := range []string{
				`href="/uk/exercises/german-bank-loan-posting"`, `href="/de/uk/lessons/de-b1"`,
				`href="#courses"`, `id="courses"`, `id="germany-title"`, `id="ukraine-title"`,
			} {
				if strings.Contains(page, shortcut) {
					t.Errorf("unexpected shortcut on homepage: %s", shortcut)
				}
			}
		})
	}
}
