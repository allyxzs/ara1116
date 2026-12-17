package main

// ARA 1116 · Mental Health Guide — pure core.
// Plain-language guidance ONLY: not therapy, diagnosis, treatment or
// crisis care. The asking-for-help card is always included.

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

const demoDate = "2026-12-17"

const crisisGuidance = "If you ever feel you might act on thoughts of harming yourself, or you feel unsafe, please reach out right now: contact your local emergency services, go to the nearest emergency department, or talk to a trusted person or a qualified mental-health professional. You deserve support, and help exists in every country — this guide cannot provide it."

type Card struct {
	Code          string
	Title         string
	WordsSimple   int
	WordsStandard int
}

var catalog = []Card{
	{Code: "stress", Title: "Stress, in plain words", WordsSimple: 70, WordsStandard: 95},
	{Code: "sleep", Title: "Sleep and the mind", WordsSimple: 66, WordsStandard: 88},
	{Code: "anxiety", Title: "Anxious feelings, explained gently", WordsSimple: 67, WordsStandard: 93},
	{Code: "low_mood", Title: "Low mood, without labels", WordsSimple: 80, WordsStandard: 107},
	{Code: "grief", Title: "Grief has no schedule", WordsSimple: 74, WordsStandard: 92},
	{Code: "focus", Title: "Focus and mental fog", WordsSimple: 59, WordsStandard: 79},
	{Code: "relationships", Title: "People are part of care", WordsSimple: 63, WordsStandard: 88},
	{Code: "asking_help", Title: "Asking for help is a skill", WordsSimple: 83, WordsStandard: 110},
}

func cardByCode(code string) (Card, bool) {
	for _, c := range catalog {
		if c.Code == code {
			return c, true
		}
	}
	return Card{}, false
}

func validTopics() []string {
	out := make([]string, 0, len(catalog))
	for _, c := range catalog {
		out = append(out, c.Code)
	}
	sort.Strings(out)
	return out
}

// readingSeconds estimates reading time at ~132 words per minute.
func (c Card) readingSeconds(level string) int {
	words := c.WordsSimple
	if level == "standard" {
		words = c.WordsStandard
	}
	return int(math.Ceil(float64(words) / 2.2))
}

type GuideInput struct {
	Topics  []string `json:"topics"`
	Level   string   `json:"level"`
	Minutes float64  `json:"minutes"`
}

type PackItem struct {
	Code  string `json:"code"`
	Value string `json:"value"`
	Note  string `json:"note"`
}

type Pack struct {
	Summary        map[string]interface{} `json:"summary"`
	Items          []PackItem             `json:"items"`
	Alerts         []map[string]string    `json:"alerts"`
	Included       []string               `json:"-"`
	Deferred       []string               `json:"-"`
	ReadingSeconds int                    `json:"-"`
}

func buildPack(in GuideInput) (Pack, error) {
	if in.Level == "" {
		in.Level = "standard"
	}
	if in.Level != "simple" && in.Level != "standard" {
		return Pack{}, fmt.Errorf("level must be simple or standard")
	}
	if in.Minutes < 1 || in.Minutes > 120 {
		return Pack{}, fmt.Errorf("minutes must be between 1 and 120")
	}
	seen := map[string]bool{}
	var requested []string
	for _, t := range in.Topics {
		t = strings.TrimSpace(strings.ToLower(t))
		if t == "" || seen[t] {
			continue
		}
		if _, ok := cardByCode(t); !ok {
			return Pack{}, fmt.Errorf("unknown topic %q (valid: %s)", t, strings.Join(validTopics(), ", "))
		}
		seen[t] = true
		requested = append(requested, t)
	}
	// Safety first: asking-for-help is always in the pack, even over budget.
	order := []string{"asking_help"}
	for _, t := range requested {
		if t != "asking_help" {
			order = append(order, t)
		}
	}
	budget := int(in.Minutes * 60)
	pack := Pack{}
	used := 0
	for i, code := range order {
		card, _ := cardByCode(code)
		secs := card.readingSeconds(in.Level)
		if i == 0 || used+secs <= budget {
			pack.Included = append(pack.Included, code)
			used += secs
			pack.Items = append(pack.Items, PackItem{
				Code: "card_" + code, Value: fmt.Sprintf("~%ds", secs), Note: "included"})
		} else {
			pack.Deferred = append(pack.Deferred, code)
			pack.Items = append(pack.Items, PackItem{
				Code: "card_" + code, Value: fmt.Sprintf("~%ds", secs), Note: "deferred"})
		}
	}
	pack.ReadingSeconds = used
	pack.Summary = map[string]interface{}{
		"cardsIncluded":   len(pack.Included),
		"deferred":        len(pack.Deferred),
		"readingMinutes":  int(math.Ceil(float64(used) / 60)),
		"level":           in.Level,
		"topicsRequested": len(requested),
	}
	pack.Alerts = []map[string]string{
		{"code": "help_always", "level": "info"},
		{"code": "not_therapy", "level": "info"},
	}
	return pack, nil
}

var demoInput = GuideInput{Topics: []string{"stress", "sleep", "anxiety"}, Level: "standard", Minutes: 10}
