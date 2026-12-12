package main

import (
	"OLXbaSurfer/models"
	"testing"
)

func mkAd(name, price string) models.Article {
	return models.Article{Name: name, Price: price, Text: name}
}

func TestPriceKM(t *testing.T) {
	if v, ok := priceKM("15.500 KM"); !ok || v != 15500 {
		t.Errorf("expected 15500, got %v %v", v, ok)
	}
	if _, ok := priceKM("Po dogovoru"); ok {
		t.Error("'Po dogovoru' should not have a price")
	}
}

func TestNormalizeDiacritics(t *testing.T) {
	if got := normalize("Šiber  ČETIRI"); got != "siber cetiri" {
		t.Errorf("normalize returned %q", got)
	}
}

func TestPresetFilters(t *testing.T) {
	all := FilterConfig{Diesel: true, AWD: true, Sedan: true, Sunroof: true}

	cases := []struct {
		name  string
		ad    models.Article
		match bool
	}{
		{"sve ispunjeno", mkAd("Audi A4 2.0 TDI quattro limuzina šiber", "22.900 KM"), true},
		{"karavan", mkAd("Audi A4 Avant 2.0 TDI quattro šiber", "22.900 KM"), false},
		{"benzin", mkAd("Audi A4 2.0 TFSI quattro šiber", "22.900 KM"), false},
		{"nema quattro", mkAd("Audi A4 2.0 TDI šiber", "22.900 KM"), false},
		{"nema šibera", mkAd("Audi A4 2.0 TDI quattro", "22.900 KM"), false},
		{"panoramski krov", mkAd("Audi A4 2.0 TDI xDrive panoramski krov", "22.900 KM"), true},
	}

	for _, c := range cases {
		if got := all.Match(c.ad); got != c.match {
			t.Errorf("%s: expected %v, got %v", c.name, c.match, got)
		}
	}
}

func TestPriceAndKeywordFilters(t *testing.T) {
	fc := FilterConfig{
		PriceMax:       25000,
		MustInclude:    []string{"audi", "a4"},
		MustNotInclude: []string{"dijelovi"},
	}

	if !fc.Match(mkAd("Audi A4 2.0 TDI", "20.000 KM")) {
		t.Error("should match: cheap enough and contains audi a4")
	}
	if fc.Match(mkAd("Audi A4 2.0 TDI", "30.000 KM")) {
		t.Error("should not match: over price limit")
	}
	if fc.Match(mkAd("Audi A4 2.0 TDI", "Po dogovoru")) {
		t.Error("should not match: no price while price filter is active")
	}
	if fc.Match(mkAd("Audi A4 dijelovi", "100 KM")) {
		t.Error("should not match: contains excluded word")
	}
	if fc.Match(mkAd("BMW 320d", "20.000 KM")) {
		t.Error("should not match: missing required word")
	}
}
