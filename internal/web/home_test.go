package web

import (
	"bytes"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestHomeShowsTheSameLocalizedBrandLinkInHeaderAndFooter(t *testing.T) {
	router := NewRouter()
	for _, language := range homeLanguages() {
		t.Run(language.tag, func(t *testing.T) {
			path := "/" + language.tag
			page := getLearningPage(t, router, path, "")
			for _, element := range []string{"header", "footer"} {
				_, afterStart, found := strings.Cut(page, "<"+element+" ")
				region, _, closed := strings.Cut(afterStart, "</"+element+">")
				_, afterLink, linked := strings.Cut(region, `<a class="brand" href="`+path+`"`)
				brand, _, endLink := strings.Cut(afterLink, "</a>")
				if !found || !closed || !linked || !endLink || !strings.Contains(brand, "ib<span>.</span>") ||
					!strings.Contains(brand, `lang="de">Ich, der`) || !strings.Contains(brand, "<strong>Buchhalter</strong>") {
					t.Errorf("the %s should show the ib. brand and link to %s", element, path)
				}
			}
		})
	}
}

func TestPublicPagesUseTheIBFavicon(t *testing.T) {
	router := NewRouter()
	for _, path := range []string{"/uk", "/de/courses/german-accounting", bankLoanExercisePath} {
		t.Run(path, func(t *testing.T) {
			page := getLearningPage(t, router, path, "")
			head, _, _ := strings.Cut(page, "</head>")
			const icon = `rel="icon" type="image/svg+xml" sizes="any" href="data:image/svg+xml,`
			_, afterIcon, found := strings.Cut(head, icon)
			payload, _, closed := strings.Cut(afterIcon, `"`)
			if !found || !closed {
				t.Fatal("expected an SVG favicon in the page head")
			}
			svg, err := url.PathUnescape(payload)
			if err != nil {
				t.Fatalf("decode the favicon: %v", err)
			}
			var mark struct {
				XMLName xml.Name  `xml:"svg"`
				Text    string    `xml:"text"`
				Dot     *struct{} `xml:"circle"`
			}
			if err := xml.Unmarshal([]byte(svg), &mark); err != nil || mark.Text != "ib" || mark.Dot == nil {
				t.Errorf("expected a valid SVG with the ib. mark, got %q (%v)", svg, err)
			}
		})
	}
}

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
