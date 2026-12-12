package main

import (
	"OLXbaSurfer/mail"
	"OLXbaSurfer/models"
	"io/ioutil"
	"path/filepath"
	"testing"
)

type fakeClient struct{ ads []models.Article }

func (f *fakeClient) SearchArticlesWithQuery(string) ([]models.Article, error) {
	return f.ads, nil
}

func TestLoadSettingsFromFileAndFlags(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")
	content := `{"query":"audi a4","interval_hours":3,"smtp":{"host":"smtp.example.com","to":"me@example.com"},
	"filters":{"diesel":true,"awd":true}}`
	if err := ioutil.WriteFile(cfgPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, once, err := loadSettings([]string{"-config", cfgPath, "-interval", "2"})
	if err != nil {
		t.Fatal(err)
	}
	if once {
		t.Error("once should be false")
	}
	if cfg.Query != "audi a4" {
		t.Errorf("query from file expected, got %q", cfg.Query)
	}
	if cfg.IntervalHours != 2 {
		t.Errorf("flag should override file interval, got %d", cfg.IntervalHours)
	}
	if !cfg.Filters.Diesel || !cfg.Filters.AWD {
		t.Error("filters from file not loaded")
	}
	if cfg.WorkDir != filepath.Join("data", "audi-a4") {
		t.Errorf("default working dir wrong: %q", cfg.WorkDir)
	}
}

func TestLoadSettingsRequiresQuery(t *testing.T) {
	if _, _, err := loadSettings([]string{"-config", filepath.Join(t.TempDir(), "nope.json"), "-once"}); err == nil {
		t.Error("expected error when query is missing")
	}
}

func TestCheckOnceStoresAndSkipsOldAds(t *testing.T) {
	dir := t.TempDir()
	db, err := models.NewDB(filepath.Join(dir, "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	cfg := &Config{Query: "audi a4", Filters: FilterConfig{Diesel: true}}
	mc := mail.NewMailClientWithMailConfig(mail.Config{SMTPHost: "invalid.localhost", SMTPPort: 25})

	client := &fakeClient{ads: []models.Article{
		{ID: 1, Name: "Audi A4 2.0 TDI", Price: "10.000 KM", Text: "Audi A4 2.0 TDI"},
		{ID: 2, Name: "Audi A4 2.0 benzin", Price: "9.000 KM", Text: "Audi A4 2.0 benzin"},
	}}

	// Prvi prolaz: samo spremanje, bez obavijesti.
	if err := checkOnce(cfg, client, db, mc, false); err != nil {
		t.Fatal(err)
	}
	if !db.DoesArticleExist(1) || !db.DoesArticleExist(2) {
		t.Error("both ads should be stored after first run")
	}

	// Drugi prolaz s novim oglasom: spremljeni ostaju, novi se pamti.
	client.ads = append(client.ads, models.Article{ID: 3, Name: "Audi A4 TDI", Price: "12.000 KM", Text: "Audi A4 TDI"})
	if err := checkOnce(cfg, client, db, mc, true); err != nil {
		t.Fatal(err)
	}
	if !db.DoesArticleExist(3) {
		t.Error("new ad should be stored")
	}
}
