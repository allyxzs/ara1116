package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

const port = 11160

func writeJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// flatInput accepts topics as array (JSON file) or comma string (web form).
type flatInput struct {
	TopicsRaw json.RawMessage `json:"topics"`
	Level     string          `json:"level"`
	Minutes   float64         `json:"minutes"`
}

func parseGuideInput(data []byte) (GuideInput, error) {
	var flat flatInput
	if err := json.Unmarshal(data, &flat); err != nil {
		return GuideInput{}, err
	}
	in := GuideInput{Level: flat.Level, Minutes: flat.Minutes}
	if len(flat.TopicsRaw) > 0 {
		var arr []string
		if err := json.Unmarshal(flat.TopicsRaw, &arr); err == nil {
			in.Topics = arr
		} else {
			var s string
			if err := json.Unmarshal(flat.TopicsRaw, &s); err != nil {
				return GuideInput{}, fmt.Errorf("topics must be a list or comma-separated string")
			}
			in.Topics = strings.Split(s, ",")
		}
	}
	if in.Minutes == 0 {
		in.Minutes = 10
	}
	return in, nil
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			writeJSON(w, 404, map[string]string{"error": "not found"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pageHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]interface{}{"ok": true, "agente": "ara1116", "porta": port})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		pack, err := buildPack(demoInput)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, pack)
	})
	mux.HandleFunc("/api/guide", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		var data []byte
		buf := make([]byte, 4096)
		for {
			n, err := r.Body.Read(buf)
			data = append(data, buf[:n]...)
			if len(data) > 100000 || err != nil {
				break
			}
		}
		in, err := parseGuideInput(data)
		if err == nil {
			var pack Pack
			pack, err = buildPack(in)
			if err == nil {
				writeJSON(w, 200, pack)
				return
			}
		}
		writeJSON(w, 400, map[string]string{"error": err.Error()})
	})
	return mux
}

func serve() error {
	fmt.Printf("ARA 1116 Mental Health Guide at http://127.0.0.1:%d\n", port)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", port), handler())
}
