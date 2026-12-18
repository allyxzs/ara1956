package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	if healthJSON() != `{"ok":true,"agente":"ara1956","porta":19560}` {
		t.Fatal(healthJSON())
	}
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 {
		t.Fatal(rec.Code)
	}
}

func TestDemoAndPost(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "danger_count") {
		t.Fatal(rec.Code, rec.Body.String())
	}
	body := strings.NewReader(`{"readings":[{"item":"Soup","kind":"hot-hold","temp_c":57}]}`)
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/temperatures", body))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"danger"`) {
		t.Fatal(rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/temperatures", strings.NewReader(`{}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatal(rec.Code)
	}
}

func TestPageTrilingualWithDisclaimer(t *testing.T) {
	for _, needle := range []string{
		"Food Safety Temperature Log", "Registro de Temperaturas e Segurança Alimentar",
		"Registro de Temperaturas y Seguridad Alimentaria",
		`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"localStorage", "ara1956-lang", "documentElement.lang",
		"does NOT replace official food-safety regulations",
		"NÃO substitui normas oficiais de segurança alimentar",
		"NO sustituye las normas oficiales de seguridad alimentaria",
	} {
		if !strings.Contains(pagina, needle) {
			t.Errorf("page missing %q", needle)
		}
	}
	for _, key := range []string{"title", "slogan", "inputLabel", "run", "resultLabel", "disclaimer", "footer", "stat1", "stat4"} {
		if c := strings.Count(pagina, `"`+key+`":`); c != 3 {
			t.Errorf("i18n key %s appears %d times, want 3", key, c)
		}
	}
}

func TestReadmesLink(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		if !strings.Contains(s, "README.pt-BR.md") || !strings.Contains(s, "README.es.md") || !strings.Contains(s, "assets/demo.gif") {
			t.Errorf("%s missing links/demo", f)
		}
	}
}
