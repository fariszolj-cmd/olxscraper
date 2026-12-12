package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"OLXbaSurfer/models"
)

// FilterConfig određuje koji oglasi prolaze. Sve što je false/0/prazno se ignoriše.
type FilterConfig struct {
	Diesel         bool     `json:"diesel"`    // dizel motor (tdi, cdi, dci, hdi...)
	AWD            bool     `json:"awd"`       // pogon na sva 4 točka (quattro, xdrive, 4matic...)
	Sedan          bool     `json:"sedan"`     // isključi karavane (avant, karavan, touring...)
	Sunroof        bool     `json:"sunroof"`   // mora imati šiber ili panoramski krov
	PriceMin       float64  `json:"price_min"` // KM, 0 = bez donje granice
	PriceMax       float64  `json:"price_max"` // KM, 0 = bez gornje granice
	YearMin        int      `json:"year_min"`
	YearMax        int      `json:"year_max"`
	MustInclude    []string `json:"must_include"`     // sve ove riječi moraju biti u oglasu
	MustNotInclude []string `json:"must_not_include"` // nijedna od ovih riječi ne smije biti u oglasu
}

var normReplacer = strings.NewReplacer("č", "c", "ć", "c", "š", "s", "ž", "z", "đ", "d")

// normalize pretvara tekst u mala slova bez dijakritike, tako da "Šiber", "siber" i "ŠIBER" budu isto.
func normalize(s string) string {
	s = normReplacer.Replace(strings.ToLower(s))
	return strings.Join(strings.Fields(s), " ")
}

var (
	reDiesel  = regexp.MustCompile(`\b(dizel|diesel|tdi|cdi|dci|hdi|jtd|tdci|crdi|d4d|bluehdi|dtec)\b`)
	reAWD     = regexp.MustCompile(`\b(quattro|xdrive|4matic|4motion|4x4|4wd|awd|allrad|sva (4|cetiri)( tocka)?|pogon na (sva )?(4|cetiri)( tocka)?)\b`)
	reWagon   = regexp.MustCompile(`\b(avant|karavan|touring|kombi|variant|estate|wagon|sportback)\b`)
	reSunroof = regexp.MustCompile(`\b(siber|sunroof|panoramsk[a-z]*|panorama|otvorivi krov)\b`)
	reYear    = regexp.MustCompile(`\b(19[5-9][0-9]|20[0-3][0-9])\b`)
)

// Match vraća true ako oglas prolazi sve aktivne filtere.
func (fc FilterConfig) Match(a models.Article) bool {
	text := normalize(a.Name + " " + a.Category + " " + a.Text)

	if fc.Diesel && !reDiesel.MatchString(text) {
		return false
	}
	if fc.AWD && !reAWD.MatchString(text) {
		return false
	}
	if fc.Sedan && reWagon.MatchString(text) {
		return false
	}
	if fc.Sunroof && !reSunroof.MatchString(text) {
		return false
	}

	if fc.PriceMin > 0 || fc.PriceMax > 0 {
		price, ok := priceKM(a.Price)
		if !ok {
			return false // "Po dogovoru" nema cijenu, pa ne prolazi filter cijene
		}
		if fc.PriceMin > 0 && price < fc.PriceMin {
			return false
		}
		if fc.PriceMax > 0 && price > fc.PriceMax {
			return false
		}
	}

	if fc.YearMin > 0 || fc.YearMax > 0 {
		year, err := strconv.Atoi(reYear.FindString(text))
		if err != nil {
			return false // godina nije navedena u oglasu
		}
		if fc.YearMin > 0 && year < fc.YearMin {
			return false
		}
		if fc.YearMax > 0 && year > fc.YearMax {
			return false
		}
	}

	for _, w := range fc.MustInclude {
		if strings.TrimSpace(w) == "" {
			continue
		}
		if !hasWord(text, w) {
			return false
		}
	}
	for _, w := range fc.MustNotInclude {
		if strings.TrimSpace(w) == "" {
			continue
		}
		if hasWord(text, w) {
			return false
		}
	}

	return true
}

// Describe vraća kratak opis aktivnih filtera, za log.
func (fc FilterConfig) Describe() string {
	var parts []string
	if fc.Diesel {
		parts = append(parts, "dizel")
	}
	if fc.AWD {
		parts = append(parts, "sva 4 točka")
	}
	if fc.Sedan {
		parts = append(parts, "bez karavana")
	}
	if fc.Sunroof {
		parts = append(parts, "šiber")
	}
	if fc.PriceMin > 0 || fc.PriceMax > 0 {
		parts = append(parts, fmt.Sprintf("cijena %.0f-%.0f KM", fc.PriceMin, fc.PriceMax))
	}
	if fc.YearMin > 0 || fc.YearMax > 0 {
		parts = append(parts, fmt.Sprintf("godište %d-%d", fc.YearMin, fc.YearMax))
	}
	if len(fc.MustInclude) > 0 {
		parts = append(parts, "mora sadržavati: "+strings.Join(fc.MustInclude, ", "))
	}
	if len(fc.MustNotInclude) > 0 {
		parts = append(parts, "ne smije: "+strings.Join(fc.MustNotInclude, ", "))
	}
	if len(parts) == 0 {
		return "bez filtera"
	}
	return strings.Join(parts, " | ")
}

// priceKM izvlači broj iz cijene, npr. "15.500 KM" -> 15500.
func priceKM(s string) (float64, bool) {
	digits := ""
	for _, r := range s {
		if r >= '0' && r <= '9' {
			digits += string(r)
		}
	}
	if digits == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(digits, 64)
	return v, err == nil
}

// hasWord traži riječ kao cijelu riječ, da "a4" ne pogodi "ba4".
func hasWord(text, word string) bool {
	w := normalize(word)
	re, err := regexp.Compile(`\b` + regexp.QuoteMeta(w) + `\b`)
	if err != nil {
		return false
	}
	return re.MatchString(text)
}
