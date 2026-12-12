package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Config sadrži sve postavke. Učitava se iz config.json, a flagovi navedeni
// u komandnoj liniji imaju prednost nad fajlom.
type Config struct {
	Query         string       `json:"query"`
	WorkDir       string       `json:"working_dir"`
	IntervalHours uint         `json:"interval_hours"`
	ClearData     bool         `json:"-"` // samo preko -clear flaga, da se baza slučajno ne obriše
	SMTP          SMTPConfig   `json:"smtp"`
	Filters       FilterConfig `json:"filters"`
}

// SMTPConfig su podaci za slanje emaila.
type SMTPConfig struct {
	Host string `json:"host"`
	Port int    `json:"port"`
	User string `json:"user"`
	Pass string `json:"pass"`
	To   string `json:"to"`
}

var nonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

// loadSettings čita config.json i flagove i vraća gotovu konfiguraciju.
// Vraća i to da li je pokrenut jednokratni režim (-once).
func loadSettings(args []string) (*Config, bool, error) {
	fs := flag.NewFlagSet("OLXbaSurfer", flag.ContinueOnError)
	configPath := fs.String("config", "config.json", "putanja do konfiguracijskog fajla")
	query := fs.String("query", "", "pretraga za OLX.ba, npr. \"audi a4 2.0 tdi\"")
	workDir := fs.String("working-dir", "", "mapa za bazu, log i CSV (podrazumijevano data/<upit>)")
	clear := fs.Bool("clear", false, "obriši sve spremljene oglase prije starta")
	smtpHost := fs.String("smtp", "", "SMTP server, npr. smtp.gmail.com")
	smtpPort := fs.Int("smtp-port", 587, "SMTP port")
	smtpUser := fs.String("smtp-user", "", "SMTP korisničko ime")
	smtpPass := fs.String("smtp-pass", "", "SMTP lozinka (ili postavi OLX_SMTP_PASS)")
	email := fs.String("email", "", "adresa na koju stižu obavijesti")
	interval := fs.Uint("interval", 1, "interval pretrage u satima")
	once := fs.Bool("once", false, "pretraži jednom, ispiši rezultate i sačuvaj CSV, pa izađi")

	if err := fs.Parse(args); err != nil {
		return nil, false, err
	}

	// Uzimamo samo flagove koje je korisnik stvarno upisao, ostale ostavljamo iz config.json.
	explicit := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { explicit[f.Name] = true })

	cfg := Config{IntervalHours: 1, SMTP: SMTPConfig{Port: 587}}

	if _, err := os.Stat(*configPath); err == nil {
		data, err := ioutil.ReadFile(*configPath)
		if err != nil {
			return nil, false, err
		}
		if err := json.Unmarshal(data, &cfg); err != nil {
			return nil, false, fmt.Errorf("neispravan %s: %v", *configPath, err)
		}
	} else if explicit["config"] {
		return nil, false, fmt.Errorf("fajl %s ne postoji", *configPath)
	}

	if explicit["query"] {
		cfg.Query = *query
	}
	if explicit["working-dir"] {
		cfg.WorkDir = *workDir
	}
	if explicit["clear"] {
		cfg.ClearData = *clear
	}
	if explicit["smtp"] {
		cfg.SMTP.Host = *smtpHost
	}
	if explicit["smtp-port"] {
		cfg.SMTP.Port = *smtpPort
	}
	if explicit["smtp-user"] {
		cfg.SMTP.User = *smtpUser
	}
	if explicit["smtp-pass"] {
		cfg.SMTP.Pass = *smtpPass
	}
	if explicit["email"] {
		cfg.SMTP.To = *email
	}
	if explicit["interval"] {
		cfg.IntervalHours = *interval
	}

	if cfg.SMTP.Pass == "" {
		cfg.SMTP.Pass = os.Getenv("OLX_SMTP_PASS")
	}
	if strings.TrimSpace(cfg.Query) == "" {
		return nil, false, fmt.Errorf("upit nije postavljen: upiši \"query\" u config.json ili koristi -query")
	}
	if cfg.IntervalHours == 0 {
		cfg.IntervalHours = 1
	}
	if cfg.WorkDir == "" {
		cfg.WorkDir = filepath.Join("data", slugify(cfg.Query))
	}
	if !*once && (cfg.SMTP.Host == "" || cfg.SMTP.To == "") {
		return nil, false, fmt.Errorf("za email obavijesti postavi smtp.host i smtp.to (ili koristi -once)")
	}

	return &cfg, *once, nil
}

// slugify pravi ime mape od upita, npr. "audi a4 2.0 tdi" -> "audi-a4-2-0-tdi".
func slugify(s string) string {
	s = strings.Trim(nonAlnum.ReplaceAllString(normalize(s), "-"), "-")
	if s == "" {
		return "default"
	}
	return s
}
