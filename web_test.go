package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	for _, path := range []string{"/api/health", "/api/demo"} {
		rec := httptest.NewRecorder()
		handler().ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != 200 {
			t.Fatalf("%s -> %d", path, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var h map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &h); err != nil || h["agente"] != "ara1404" || h["porta"] != float64(14040) {
		t.Fatalf("health body: %s", rec.Body.String())
	}
}

func TestFindEndpoint(t *testing.T) {
	body := strings.NewReader(`{"hemisphere":"south","month":12,"hour":22,"latitude":-23.5}`)
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/find", body))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Orion") {
		t.Fatalf("find: %d %s", rec.Code, rec.Body.String())
	}
	bad := httptest.NewRecorder()
	handler().ServeHTTP(bad, httptest.NewRequest("POST", "/api/find", strings.NewReader(`{"hemisphere":"x"}`)))
	if bad.Code != 400 {
		t.Fatalf("bad input should be 400, got %d", bad.Code)
	}
	_ = http.MethodPost
}

func TestTrilingualPage(t *testing.T) {
	m := regexp.MustCompile(`(?s)<script id="i18n-data" type="application/json">(.*?)</script>`).FindStringSubmatch(pageHTML)
	if m == nil {
		t.Fatal("i18n JSON not embedded")
	}
	var dicts map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &dicts); err != nil {
		t.Fatal(err)
	}
	if len(dicts) != 3 {
		t.Fatalf("want 3 languages, got %d", len(dicts))
	}
	en := dicts["en"]
	for _, lang := range []string{"pt", "es"} {
		if len(dicts[lang]) != len(en) {
			t.Fatalf("%s key count differs", lang)
		}
		for k, v := range en {
			if dicts[lang][k] == "" || v == "" {
				t.Fatalf("empty/missing key %s in %s", k, lang)
			}
		}
	}
	for _, s := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		`localStorage.getItem("ara1404-lang") || "en"`, `localStorage.setItem("ara1404-lang"`,
		`<html lang="en">`} {
		if !strings.Contains(pageHTML, s) {
			t.Fatalf("page missing %s", s)
		}
	}
	if regexp.MustCompile(`https?://`).MatchString(pageHTML) {
		t.Fatal("page must not reference external resources")
	}
}

func TestReadmes(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s missing", f)
		}
		head := string(raw)
		if len(head) > 400 {
			head = head[:400]
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if other != f && !strings.Contains(head, other) {
				t.Fatalf("%s must link %s at the top", f, other)
			}
		}
		if !strings.Contains(string(raw), "assets/demo.gif") || !strings.Contains(string(raw), "127.0.0.1:14040") {
			t.Fatalf("%s incomplete", f)
		}
	}
}
