# OLXbaSurfer

Pretraga OLX.ba oglasa koja pamti šta je već viđeno i šalje email samo za nove oglase
koji zadovoljavaju tvoje filtere (dizel, pogon na 4 točka, limuzina, šiber, cijena, godište...).

## Brzi start

Potreban je Go 1.16 ili noviji (https://go.dev/dl/).

1. Pokreni skriptu. Prvi put napravi `config.json` iz primjera i zaustavi se:
   - Linux / macOS: `./run.sh`
   - Windows: `run.bat`
2. Otvori `config.json` i upiši:
   - `query`: šta tražiš, npr. `"audi a4 2.0 tdi"`
   - `smtp.user`, `smtp.to`: tvoj email (za Gmail treba "App password", ne obična lozinka)
   - lozinku u `smtp.pass` ili u varijablu okruženja `OLX_SMTP_PASS` (preporučeno, da ne ostane u fajlu)
   - filtere (vidi dolje)
3. Pokreni ponovo:
   - `./run.sh` ili `run.bat`: pretraga svaki sat, email za nove oglase
   - `./run.sh -once` ili `run.bat -once`: jednokratna pretraga, ispis u konzoli i `rezultati.csv`

Prvi prolaz samo zapamti postojeće oglase (bez emaila), pa emailovi stižu samo za oglase koji se pojave poslije.
Ako želiš da krene ispočetka, pokreni s `-clear`.

## Filteri (config.json, sekcija "filters")

| Filter | Šta znači |
|---|---|
| `diesel` | oglas mora biti dizel (tdi, cdi, dci, hdi, jtd...) |
| `awd` | pogon na sva 4 točka (quattro, xdrive, 4matic, 4motion, 4x4...) |
| `sedan` | isključuje karavane (avant, karavan, touring, kombi...) |
| `sunroof` | mora imati šiber ili panoramski krov |
| `price_min`, `price_max` | cijena u KM (0 = bez ograničenja) |
| `year_min`, `year_max` | godište, traži se u tekstu oglasa |
| `must_include` | sve ove riječi moraju biti u oglasu, npr. `["audi", "a4"]` |
| `must_not_include` | nijedna od ovih riječi ne smije biti u oglasu |

Filteri rade nad tekstom oglasa, jer OLX API ne vraća sva polja (gorivo, km, pogon) kao zasebne podatke.
Oglas koji ne spominje pogon ili gorivo neće proći filtere `awd` i `diesel`. Ako ti je to previše strogo,
isključi ih i provjeri rezultate ručno.

## Više pretraga istovremeno

Svaki upit dobija svoju mapu (`data/<upit>`) sa vlastitom bazom, pa možeš imati više `config.json` fajlova:

```
./run.sh -config a4.json
./run.sh -config golf.json
```

## Sve opcije u komandnoj liniji

`-config`, `-query`, `-email`, `-smtp`, `-smtp-port`, `-smtp-user`, `-smtp-pass`, `-interval`, `-working-dir`, `-clear`, `-once`.
Flagovi imaju prednost nad `config.json`. Pun pregled: `go run . -h`.

## Fajlovi

- `data/<upit>/db`: baza viđenih oglasa
- `data/<upit>/olxbasurfer.log`: log
- `data/<upit>/rezultati.csv`: rezultat jednokratne pretrage (`-once`)

## Napomene

- Program koristi privatni API OLX.ba (PIK). Može prestati raditi ili se promijeniti bez upozorenja.
- Pauza od 2 s između stranica i timeout od 20 s su namjerno tu da ne opterećuješ server.
- Koristi program za lične potrebe i poštuj uslove korištenja sajta.
- SMTP mora koristiti STARTTLS port 587. Port 465 (implicit TLS) nije podržan.

## Testovi

```
go test ./...
```
