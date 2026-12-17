package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealthDemoAndGuide(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]interface{}
	_ = json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["ok"] != true || health["agente"] != "ara1116" || health["porta"] != float64(11160) {
		t.Fatalf("health = %v", health)
	}

	resp, err = http.Post(srv.URL+"/api/guide", "application/json",
		strings.NewReader(`{"topics":"stress,sleep","level":"simple","minutes":10}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("guide status %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp, err = http.Post(srv.URL+"/api/guide", "application/json",
		strings.NewReader(`{"topics":["nope"],"minutes":10}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 400 {
		t.Fatalf("bad topic status %d, want 400", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestTrilingualPageAndDictionaries(t *testing.T) {
	var dicts map[string]map[string]string
	if err := json.Unmarshal([]byte(dictionariesJSON), &dicts); err != nil {
		t.Fatal(err)
	}
	en := dicts["en"]
	for _, lang := range []string{"pt", "es"} {
		if len(dicts[lang]) != len(en) {
			t.Fatalf("%s has %d keys, en has %d", lang, len(dicts[lang]), len(en))
		}
		for k := range en {
			if strings.TrimSpace(dicts[lang][k]) == "" {
				t.Fatalf("%s.%s missing/empty", lang, k)
			}
		}
	}
	for _, lang := range []string{"en", "pt", "es"} {
		if !strings.Contains(pageHTML, `data-lang="`+lang+`"`) {
			t.Fatalf("selector missing %s", lang)
		}
	}
	if !strings.Contains(pageHTML, "localStorage.getItem('ara1116-lang')") {
		t.Fatal("saved preference read missing")
	}
	if !strings.Contains(pageHTML, "localStorage.setItem('ara1116-lang'") {
		t.Fatal("saved preference write missing")
	}
	if !strings.Contains(pageHTML, `<html lang="en">`) {
		t.Fatal("EN default missing")
	}
	if strings.Contains(pageHTML, "https://") {
		t.Fatal("external resource in page")
	}
	// Crisis guidance in all three languages, generic (no invented number).
	for _, frag := range []string{"local emergency services", "serviços de emergência locais", "servicios de emergencia locales"} {
		if !strings.Contains(pageHTML, frag) {
			t.Fatalf("crisis guidance missing %q", frag)
		}
	}
	// Every catalog card has trilingual text.
	for _, c := range catalog {
		for _, lang := range []string{"en", "pt", "es"} {
			if dicts[lang]["card_"+c.Code+"_body"] == "" {
				t.Fatalf("%s card %s body missing", lang, c.Code)
			}
		}
	}
}

func TestReadmesLinkEachOther(t *testing.T) {
	files := []string{"README.md", "README.pt-BR.md", "README.es.md"}
	for _, name := range files {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		head := string(data)
		if len(head) > 1200 {
			head = head[:1200]
		}
		for _, other := range files {
			if other != name && !strings.Contains(head, other) {
				t.Fatalf("%s must link %s at the top", name, other)
			}
		}
		if !strings.Contains(string(data), "assets/demo.gif") {
			t.Fatalf("%s must show demo.gif", name)
		}
		if !strings.Contains(string(data), "127.0.0.1:11160") {
			t.Fatalf("%s must document the local port", name)
		}
	}
}
