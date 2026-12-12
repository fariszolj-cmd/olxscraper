package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"OLXbaSurfer/api"
	"OLXbaSurfer/mail"
	"OLXbaSurfer/models"
)

func main() {
	if isUIMode(os.Args[1:]) {
		runUIMode(os.Args[1:])
		return
	}

	cfg, once, err := loadSettings(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Greška:", err)
		fmt.Fprintln(os.Stderr, "Pomoć: OLXbaSurfer -h   |   primjer: config.example.json")
		os.Exit(2)
	}

	if err := os.MkdirAll(cfg.WorkDir, 0755); err != nil {
		fmt.Fprintln(os.Stderr, "Ne mogu napraviti radnu mapu:", err)
		os.Exit(1)
	}
	logFile, err := os.OpenFile(filepath.Join(cfg.WorkDir, "olxbasurfer.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ne mogu otvoriti log:", err)
		os.Exit(1)
	}
	defer logFile.Close()
	log.SetOutput(io.MultiWriter(os.Stderr, logFile))

	log.Printf("Upit: %q | filteri: %s", cfg.Query, cfg.Filters.Describe())
	client := api.NewOLXClient()

	if once {
		runOnce(cfg, client)
		return
	}
	runLoop(cfg, client)
}

// runOnce pretražuje jednom, ispisuje rezultate i sprema CSV. Ne dira bazu i ne šalje email.
func runOnce(cfg *Config, client api.Client) {
	all, err := client.SearchArticlesWithQuery(cfg.Query)
	if err != nil {
		log.Printf("Greška pri pretrazi: %v", err)
		fmt.Println("Pretraga nije uspjela:", err)
		return
	}

	var matches []models.Article
	for _, a := range all {
		if cfg.Filters.Match(a) {
			matches = append(matches, a)
		}
	}

	for _, a := range matches {
		fmt.Printf("%s | %s | %s\n    %s\n", a.Price, a.Name, a.Category, articleLink(a.ID))
	}

	path := filepath.Join(cfg.WorkDir, "rezultati.csv")
	if err := writeCSV(path, matches); err != nil {
		log.Printf("Ne mogu spremiti CSV: %v", err)
	}
	fmt.Printf("\nOglasa za upit: %d, nakon filtera: %d. CSV: %s\n", len(all), len(matches), path)
}

// runLoop pretražuje na zadatom intervalu i šalje email za nove oglase koji prolaze filtere.
func runLoop(cfg *Config, client api.Client) {
	db, err := models.NewDB(filepath.Join(cfg.WorkDir, "db"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if cfg.ClearData {
		log.Println("-clear: brišem sve spremljene oglase")
		db.DropAll()
	}

	// Prvi put za ovaj upit samo spremamo oglase bez slanja emaila,
	// da ne dobiješ desetine obavijesti odjednom.
	notify := db.GetSetQuery(cfg.Query) != nil

	mailClient := mail.NewMailClientWithMailConfig(mail.Config{
		SMTPHost:    cfg.SMTP.Host,
		SMTPPass:    cfg.SMTP.Pass,
		SMTPPort:    cfg.SMTP.Port,
		SMTPUser:    cfg.SMTP.User,
		NotifyEmail: cfg.SMTP.To,
	})

	ticker := time.NewTicker(time.Duration(cfg.IntervalHours) * time.Hour)
	defer ticker.Stop()

	for {
		if err := checkOnce(cfg, client, db, mailClient, notify); err != nil {
			log.Printf("Greška pri pretrazi: %v. Pokušaću ponovo za %d h.", err, cfg.IntervalHours)
		} else {
			notify = true
		}
		<-ticker.C
	}
}

// checkOnce pretražuje, sprema nove oglase i šalje obavijest za nove koji prolaze filtere.
func checkOnce(cfg *Config, client api.Client, db *models.DB, mc *mail.Client, notify bool) error {
	all, err := client.SearchArticlesWithQuery(cfg.Query)
	if err != nil {
		return err
	}

	var fresh []models.Article
	newCount := 0
	for _, a := range all {
		if db.DoesArticleExist(a.ID) {
			continue
		}
		if err := db.StoreArticle(&a); err != nil {
			log.Printf("Ne mogu spremiti oglas %d: %v", a.ID, err)
			continue
		}
		newCount++
		if notify && cfg.Filters.Match(a) {
			fresh = append(fresh, a)
		}
	}

	log.Printf("Pronađeno %d oglasa, novih: %d, za slanje: %d", len(all), newCount, len(fresh))
	if len(fresh) > 0 {
		mc.NotifyAboutArticles(fresh) // greška se već loguje unutar funkcije
	}
	return nil
}

func articleLink(id uint64) string {
	return "https://www.olx.ba/artikal/" + strconv.FormatUint(id, 10)
}

func writeCSV(path string, articles []models.Article) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	if err := w.Write([]string{"id", "naslov", "cijena", "kategorija", "link"}); err != nil {
		return err
	}
	for _, a := range articles {
		row := []string{strconv.FormatUint(a.ID, 10), a.Name, a.Price, a.Category, articleLink(a.ID)}
		if err := w.Write(row); err != nil {
			return err
		}
	}
	return w.Error()
}
