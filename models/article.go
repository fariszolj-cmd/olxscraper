package models

import (
	"encoding/json"
	"strings"

	"OLXbaSurfer/helpers"

	"github.com/dgraph-io/badger"
)

// Article is a listing on OLX.ba.
type Article struct {
	ID       uint64 `json:"id"`
	Name     string `json:"naslov"`
	Price    string `json:"cijena"`
	Category string `json:"kategorija"`
	// Text sadrži sve tekstualne podatke oglasa (osim linkova), koristi se za filtriranje.
	Text string `json:"-"`
}

type articleAlias Article

// UnmarshalJSON čita poznata polja i skuplja sve ostale tekstualne vrijednosti u Text.
func (a *Article) UnmarshalJSON(data []byte) error {
	var alias articleAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}

	var fields map[string]interface{}
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}

	var parts []string
	for key, value := range fields {
		s, ok := value.(string)
		if !ok || s == "" || key == "slika" || strings.HasPrefix(s, "http") {
			continue
		}
		parts = append(parts, s)
	}
	alias.Text = strings.Join(parts, " ")

	*a = Article(alias)
	return nil
}

// StoreArticle stores article to underyling database.
func (db *DB) StoreArticle(article *Article) error {
	articleData, err := json.Marshal(article)
	if err != nil {
		return err
	}

	err = db.Update(func(txn *badger.Txn) error {
		err := txn.Set([]byte(helpers.I64tob(article.ID)), articleData)
		return err
	})

	return err
}

// DoesArticleExist checks if the article exist in database.
func (db *DB) DoesArticleExist(id uint64) bool {
	err := db.View(func(txn *badger.Txn) error {
		article, err := txn.Get(helpers.I64tob(id))
		if err != nil {
			return err
		}

		err = article.Value(func(val []byte) error {
			return nil
		})
		return err
	})

	return err == nil
}
