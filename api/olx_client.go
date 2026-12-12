package api

import (
	"OLXbaSurfer/models"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const (
	defaultBaseURL = "https://api.pik.ba/"
	userAgent      = "OLXbaSurfer/2.0 (licni projekat)"
	maxPages       = 30              // sigurnosna granica, da petlja nikad ne traje beskonačno
	pageDelay      = 2 * time.Second // pauza između stranica da ne opterećujemo server
)

// OLXClient communicates with OLX.ba via its API to retrieve requested data.
type OLXClient struct {
	baseURL string
	http    *http.Client
}

// NewOLXClient constructs and returns an OLXClient object that is ready for use.
func NewOLXClient() Client {
	return &OLXClient{
		baseURL: defaultBaseURL,
		http:    &http.Client{Timeout: 20 * time.Second},
	}
}

// SearchArticlesWithQuery runs a query over all result pages and returns the articles found.
// Ako dođe do greške, vraća oglase prikupljene do tog trenutka i grešku.
func (c *OLXClient) SearchArticlesWithQuery(query string) ([]models.Article, error) {
	articles := []models.Article{}

	for page := 1; page <= maxPages; page++ {
		if page > 1 {
			time.Sleep(pageDelay)
		}

		urlString := c.baseURL + "artikli?stranica=" + strconv.Itoa(page) + "&trazilica=" + url.QueryEscape(query)
		req, err := http.NewRequest("GET", urlString, nil)
		if err != nil {
			return articles, err
		}
		req.Header.Set("User-Agent", userAgent)

		resp, err := c.http.Do(req)
		if err != nil {
			return articles, err
		}

		body, err := ioutil.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return articles, err
		}
		if resp.StatusCode != http.StatusOK {
			return articles, fmt.Errorf("HTTP %d od OLX API-ja", resp.StatusCode)
		}

		searchResults := models.SearchResult{}
		if err := json.Unmarshal(body, &searchResults); err != nil {
			return articles, fmt.Errorf("neispravan odgovor API-ja: %v", err)
		}
		if !searchResults.Success {
			return articles, errors.New("API call not successful")
		}
		if len(searchResults.Articles) == 0 {
			break
		}
		articles = append(articles, searchResults.Articles...)
	}

	return articles, nil
}
