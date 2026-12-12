package models

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestArticleUnmarshalKeepsTextFields(t *testing.T) {
	data := `{"id":42,"naslov":"Audi A4 2.0 TDI","cijena":"15.000 KM","kategorija":"Automobili","opis":"quattro, šiber","slika":"https://example.com/x.jpg"}`

	var a Article
	if err := json.Unmarshal([]byte(data), &a); err != nil {
		t.Fatal(err)
	}
	if a.ID != 42 || a.Name != "Audi A4 2.0 TDI" || a.Price != "15.000 KM" || a.Category != "Automobili" {
		t.Errorf("known fields wrong: %+v", a)
	}
	if !strings.Contains(a.Text, "quattro") {
		t.Errorf("Text should include extra field 'opis', got %q", a.Text)
	}
	if strings.Contains(a.Text, "example.com") {
		t.Error("Text should not include image links")
	}
}
