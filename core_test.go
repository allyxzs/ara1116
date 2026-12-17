package main

import "testing"

func TestDemoPackAlwaysIncludesAskingHelp(t *testing.T) {
	pack, err := buildPack(demoInput)
	if err != nil {
		t.Fatal(err)
	}
	if len(pack.Included) != 4 || pack.Included[0] != "asking_help" {
		t.Fatalf("included = %v", pack.Included)
	}
	if pack.Summary["cardsIncluded"] != 4 || pack.Summary["deferred"] != 0 {
		t.Fatalf("summary = %v", pack.Summary)
	}
	if pack.Summary["topicsRequested"] != 3 {
		t.Fatalf("topicsRequested = %v", pack.Summary["topicsRequested"])
	}
}

func TestBudgetDefersCardsButNeverAskingHelp(t *testing.T) {
	pack, err := buildPack(GuideInput{
		Topics:  []string{"stress", "sleep", "anxiety", "grief", "focus"},
		Level:   "standard",
		Minutes: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(pack.Included) == 0 || pack.Included[0] != "asking_help" {
		t.Fatalf("asking_help must be included: %v", pack.Included)
	}
	if len(pack.Deferred) == 0 {
		t.Fatalf("expected deferrals under a 1-minute budget: %+v", pack)
	}
}

func TestSimpleLevelReadsFaster(t *testing.T) {
	simple, _ := buildPack(GuideInput{Topics: []string{"stress"}, Level: "simple", Minutes: 30})
	standard, _ := buildPack(GuideInput{Topics: []string{"stress"}, Level: "standard", Minutes: 30})
	if simple.ReadingSeconds >= standard.ReadingSeconds {
		t.Fatalf("simple %ds should be < standard %ds", simple.ReadingSeconds, standard.ReadingSeconds)
	}
}

func TestValidation(t *testing.T) {
	if _, err := buildPack(GuideInput{Topics: []string{"nope"}, Minutes: 10}); err == nil {
		t.Fatal("unknown topic must error")
	}
	if _, err := buildPack(GuideInput{Topics: []string{"stress"}, Level: "deep", Minutes: 10}); err == nil {
		t.Fatal("unknown level must error")
	}
	if _, err := buildPack(GuideInput{Topics: []string{"stress"}, Minutes: 0}); err == nil {
		t.Fatal("zero minutes must error")
	}
}

func TestCatalogComplete(t *testing.T) {
	if len(catalog) != 8 {
		t.Fatalf("catalog has %d cards, want 8", len(catalog))
	}
	for _, c := range catalog {
		if c.WordsSimple < 40 || c.WordsStandard <= c.WordsSimple {
			t.Fatalf("card %s word counts off: %+v", c.Code, c)
		}
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() {
		t.Fatal("grafico must be deterministic")
	}
}
