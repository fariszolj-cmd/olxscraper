# OLXbaSurfer

<<<<<<< HEAD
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
=======
A small Go tool that watches OLX.ba for car listings. It remembers which listings it has already seen, applies your filters, and sends an email when a new listing matches. It also has a local web page for changing filters and running a search with one click.

> **Note:** The tool uses OLX.ba's private API (`api.pik.ba`), not a public documented API. It can stop working or change without notice. During testing, that API returned HTTP 522 (Cloudflare timeout) while olx.ba itself loaded fine.

## Features

- Periodic search (every N hours) with email notifications for new matches only
- One-off search that prints results and saves a CSV
- Local web UI at `127.0.0.1` to edit filters, save them to `config.json`, and run a search on demand
- Filters for diesel, all-wheel drive, sedan (excludes wagons), sunroof/panoramic roof, price range, model year range, and required or excluded keywords
- A separate database and log per search query, so several searches can run side by side

## Requirements

- Go 1.16 or newer (https://go.dev/dl/)
- Linux, macOS or Windows
- For email notifications: an SMTP account. Gmail works with an App password (requires 2-Step Verification).

## Quick start

1. Run the launcher. The first run creates `config.json` from `config.example.json` and stops so you can edit it.
   - Linux / macOS: `./run.sh`
   - Windows: `run.bat`
2. Edit `config.json`. At minimum set `query`. For email, also set `smtp.user` and `smtp.to`.
3. Set the SMTP password in an environment variable, not in the file:
   ```
   export OLX_SMTP_PASS="your-app-password"
   ```
4. Choose how to run:
   - `./run.sh -once`: one search, prints matches, writes `rezultati.csv`. No email, no database changes.
   - `./run.sh -ui`: opens the web UI at http://127.0.0.1:8080. Use `-port 9000` to change the port.
   - `./run.sh`: runs continuously, searching every `interval_hours` and emailing new matches.

The first continuous run only records existing listings without sending email, so you do not get a flood of notifications. Use `-clear` to reset the database and start over.

## Configuration

`config.json` example:

```json
{
  "query": "audi a4 2.0 tdi",
  "interval_hours": 1,
  "smtp": {
    "host": "smtp.gmail.com",
    "port": 587,
    "user": "sender@gmail.com",
    "pass": "",
    "to": "you@example.com"
  },
  "filters": {
    "diesel": true,
    "awd": true,
    "sedan": true,
    "sunroof": true,
    "price_min": 0,
    "price_max": 0,
    "year_min": 0,
    "year_max": 0,
    "must_include": ["audi", "a4"],
    "must_not_include": ["dijelovi", "zamjena"]
  }
}
```

| Setting | Meaning |
|---|---|
| `query` | Search text sent to OLX.ba |
| `interval_hours` | Hours between automatic searches (continuous mode) |
| `smtp.host`, `smtp.port` | SMTP server. Use port 587 (STARTTLS). Port 465 is not supported. |
| `smtp.user` | Account used to send mail |
| `smtp.pass` | SMTP password. Leave empty and use `OLX_SMTP_PASS` instead. |
| `smtp.to` | Address that receives notifications |
| `working_dir` | Optional. Defaults to `data/<query-slug>` |

Command-line flags override values from `config.json`. Run `./run.sh -h` for the full list.

### Filters

| Filter | Effect |
|---|---|
| `diesel` | Listing must mention diesel (tdi, cdi, dci, hdi, jtd, and similar) |
| `awd` | Listing must mention all-wheel drive (quattro, xdrive, 4matic, 4motion, 4x4, and similar) |
| `sedan` | Excludes listings that mention a wagon (avant, karavan, touring, kombi, and similar) |
| `sunroof` | Listing must mention a sunroof (šiber, siber, panoramski krov) |
| `price_min`, `price_max` | Price range in KM. `0` means no limit. Listings without a price are excluded when a price limit is set. |
| `year_min`, `year_max` | Model year range, taken from the listing text. Listings that do not state a year are excluded when a year limit is set. |
| `must_include` | All of these words must appear in the listing |
| `must_not_include` | None of these words may appear in the listing |

Filters match against the listing's text (title, category and other text fields returned by the API). The API response shown in the test data does not include separate fuel, mileage or year fields, so filters depend on what the listing text says. A listing that does not mention "TDI" or "quattro" will not pass those filters.

## Web UI

`./run.sh -ui` starts a server bound to `127.0.0.1` only, so it is not reachable from other machines.

- **Save** writes the form values to `config.json` (file permissions are set to `600`, since it may contain a password). SMTP settings are kept unchanged.
- **Run search** searches with the current form values, without saving, and shows matches in a table with links.

The UI does not send email and does not start the continuous loop. Use `./run.sh` for that.

## Output files

For each query, inside `data/<query>/`:

- `db/`: database of listings already seen
- `olxbasurfer.log`: log file
- `rezultati.csv`: results from `-once` (columns: id, title, price, category, link)

## Command-line reference

```
-config string       path to config file (default "config.json")
-query string        search query
-working-dir string  folder for database, log and CSV
-clear               delete stored listings before starting
-smtp string         SMTP host
-smtp-port int       SMTP port (default 587)
-smtp-user string    SMTP username
-smtp-pass string    SMTP password (prefer OLX_SMTP_PASS)
-email string        address that receives notifications
-interval uint       hours between searches (default 1)
-once                search once, print results, save CSV, then exit
-ui                  start the web UI
-port string         port for the web UI (default 8080)
```

## Running several searches

Each query uses its own folder, so you can keep separate config files:
>>>>>>> 4945376d305d9ad50527b57f2f92e5fdbe3a95cc

```
./run.sh -config a4.json
./run.sh -config golf.json
```

<<<<<<< HEAD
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
=======
Give each config its own `query`, and use a separate `working_dir` if you want to keep them fully apart.

## Testing
>>>>>>> 4945376d305d9ad50527b57f2f92e5fdbe3a95cc

```
go test ./...
```
<<<<<<< HEAD
=======

Tests cover filter logic, price parsing, config loading, article parsing, and the check cycle using a fake API client.

## Limitations

- Depends on a private, undocumented API that may be unavailable (for example HTTP 522) or change.
- Filters use text matching, so listings that do not state a detail are excluded by the detail filters.
- Only Gmail-style STARTTLS SMTP (port 587) is supported.
- Use for personal searches and respect OLX.ba's terms of use.

## Project layout

```
main.go        entry point, one-off search and continuous loop
config.go      loads config.json and command-line flags
filter.go      filter logic
ui.go          local web server and API routes
ui_page.go     HTML for the web UI
api/           OLX.ba API client
mail/          email notifications
models/        article model and database
helpers/       small utilities
run.sh / run.bat   launchers
```
>>>>>>> 4945376d305d9ad50527b57f2f92e5fdbe3a95cc
