package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strings"

	"OLXbaSurfer/api"
	"OLXbaSurfer/models"
)

// isUIMode vraća true ako je među argumentima -ui ili --ui.
func isUIMode(args []string) bool {
	for _, a := range args {
		if a == "-ui" || a == "--ui" {
			return true
		}
	}
	return false
}

// baseConfig su podrazumijevane vrijednosti kad config.json još ne postoji.
func baseConfig() Config {
	return Config{IntervalHours: 1, SMTP: SMTPConfig{Port: 587}}
}

type uiServer struct {
	path   string
	client api.Client
}

type resultItem struct {
	ID       uint64 `json:"id"`
	Name     string `json:"name"`
	Price    string `json:"price"`
	Category string `json:"category"`
	Link     string `json:"link"`
}

type searchResponse struct {
	Total   int          `json:"total"`
	Matches []resultItem `json:"matches"`
	Error   string       `json:"error,omitempty"`
}

// runUIMode pokreće lokalni web server na 127.0.0.1.
func runUIMode(args []string) {
	fs := flag.NewFlagSet("ui", flag.ExitOnError)
	configPath := fs.String("config", "config.json", "putanja do config.json")
	port := fs.String("port", "8080", "port za lokalnu stranicu")
	fs.Bool("ui", true, "pokreće web sučelje")
	fs.Parse(args)

	srv := &uiServer{path: *configPath, client: api.NewOLXClient()}

	mux := http.NewServeMux()
	mux.HandleFunc("/", srv.handleIndex)
	mux.HandleFunc("/api/config", srv.handleConfig)
	mux.HandleFunc("/api/search", srv.handleSearch)

	addr := "127.0.0.1:" + *port
	fmt.Println("Otvori u browseru: http://" + addr)
	fmt.Println("Zaustavi sa Ctrl+C.")
	if err := http.ListenAndServe(addr, mux); err != nil {
		fmt.Fprintln(os.Stderr, "Greška servera:", err)
		os.Exit(1)
	}
}

func (s *uiServer) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	io.WriteString(w, uiPage)
}

// GET vraća trenutni config.json, POST ga snima.
func (s *uiServer) handleConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		cfg := baseConfig()
		if data, err := ioutil.ReadFile(s.path); err == nil {
			if err := json.Unmarshal(data, &cfg); err != nil {
				http.Error(w, "config.json nije ispravan JSON: "+err.Error(), http.StatusInternalServerError)
				return
			}
		}
		writeJSON(w, cfg)

	case http.MethodPost:
		var cfg Config
		if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
			http.Error(w, "neispravan zahtjev", http.StatusBadRequest)
			return
		}
		if cfg.IntervalHours == 0 {
			cfg.IntervalHours = 1
		}
		data, err := json.MarshalIndent(cfg, "", "  ")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		// 0600: fajl može sadržavati SMTP lozinku, pa ga čita samo vlasnik.
		if err := ioutil.WriteFile(s.path, data, 0600); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		os.Chmod(s.path, 0600) // WriteFile ne mijenja dozvole postojećeg fajla
		log.Println("config.json sačuvan iz web sučelja")
		writeJSON(w, map[string]bool{"ok": true})

	default:
		http.Error(w, "metoda nije dozvoljena", http.StatusMethodNotAllowed)
	}
}

// POST pokreće pretragu s filterima iz forme. Ne snima config.
func (s *uiServer) handleSearch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "metoda nije dozvoljena", http.StatusMethodNotAllowed)
		return
	}
	var cfg Config
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		http.Error(w, "neispravan zahtjev", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(cfg.Query) == "" {
		writeJSON(w, searchResponse{Matches: []resultItem{}, Error: "upit je prazan"})
		return
	}

	log.Printf("Pretraga iz web sučelja: %q | %s", cfg.Query, cfg.Filters.Describe())
	all, err := s.client.SearchArticlesWithQuery(cfg.Query)
	if err != nil {
		log.Printf("Greška pri pretrazi: %v", err)
		writeJSON(w, searchResponse{Total: len(all), Matches: []resultItem{}, Error: err.Error()})
		return
	}

	resp := searchResponse{Total: len(all), Matches: []resultItem{}}
	for _, a := range all {
		if cfg.Filters.Match(a) {
			resp.Matches = append(resp.Matches, toResultItem(a))
		}
	}
	writeJSON(w, resp)
}

func toResultItem(a models.Article) resultItem {
	return resultItem{
		ID:       a.ID,
		Name:     a.Name,
		Price:    a.Price,
		Category: a.Category,
		Link:     articleLink(a.ID),
	}
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(v)
}
